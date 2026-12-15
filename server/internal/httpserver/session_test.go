package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/admin"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type authenticateFunc func(context.Context, string) (models.Principal, error)

func (f authenticateFunc) Authenticate(ctx context.Context, token string) (models.Principal, error) {
	return f(ctx, token)
}

func TestSessionMiddleware(t *testing.T) {
	for _, test := range []struct {
		name       string
		header     string
		authErr    error
		wantStatus int
		wantCalls  int
	}{
		{name: "missing", wantStatus: 401},
		{name: "missing token", header: "Bearer", wantStatus: 401},
		{name: "empty token", header: "Bearer ", wantStatus: 401},
		{name: "wrong scheme", header: "Basic secret-token", wantStatus: 401},
		{name: "extra token", header: "Bearer secret-token extra", wantStatus: 401},
		{name: "tab", header: "Bearer secret\ttoken", wantStatus: 401},
		{name: "valid", header: "Bearer secret-token", wantStatus: 204, wantCalls: 1},
		{name: "case insensitive scheme", header: "bearer secret-token", wantStatus: 204, wantCalls: 1},
		{name: "multiple spaces", header: "Bearer  secret-token", wantStatus: 204, wantCalls: 1},
		{name: "invalid session", header: "Bearer secret-token", authErr: auth.ErrInvalidSession, wantStatus: 401, wantCalls: 1},
		{name: "database failure", header: "Bearer secret-token", authErr: errors.New("database unavailable"), wantStatus: 500, wantCalls: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			mux := http.NewServeMux()
			config := huma.DefaultConfig("Test", "1.0.0")
			config.CreateHooks = nil
			api := humago.New(mux, config)
			principal := models.Principal{SessionID: 42, UserID: 7, Role: "admin", ExpiresAt: time.Now().Add(time.Hour)}
			calls := 0
			key := struct{}{}
			configureSessionAuth(api, authenticateFunc(func(ctx context.Context, token string) (models.Principal, error) {
				calls++
				if token != "secret-token" {
					t.Error("wrong token")
				}
				if ctx.Value(key) != "request" {
					t.Error("request context not propagated")
				}
				return principal, test.authErr
			}))
			handled := false
			huma.Post(api, "/protected", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
				handled = true
				if got, ok := auth.PrincipalFromContext(ctx); !ok || got != principal {
					t.Errorf("missing identity: %+v", got)
				}
				return nil, nil
			})
			req := httptest.NewRequest(http.MethodPost, "/protected", nil)
			req = req.WithContext(context.WithValue(req.Context(), key, "request"))
			req.Header.Set("Authorization", test.header)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, req)
			if response.Code != test.wantStatus {
				t.Fatalf("expected %d, got %d: %s", test.wantStatus, response.Code, response.Body.String())
			}
			if calls != test.wantCalls {
				t.Errorf("expected %d auth calls, got %d", test.wantCalls, calls)
			}
			if handled != (test.wantStatus == 204) {
				t.Error("handler executed incorrectly")
			}
			if test.wantStatus == 401 && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Error("missing bearer challenge")
			}
			if strings.Contains(response.Body.String(), "secret-token") || strings.Contains(response.Body.String(), "database unavailable") {
				t.Error("response exposes secrets or database details")
			}
		})
	}
}

func TestPublicRoutesAndLogoutProtection(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	// A nil service proves these requests never access session authentication.
	registerRoutes(api, "test", nil, nil, nil, nil)
	for _, test := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/health", "", 200},
		{"POST", "/auth/login", `{}`, 422},
		{"POST", "/auth/register", `{}`, 422},
		{"POST", "/auth/logout", "", 401},
		{"GET", "/auth/session", "", 401},
		{"GET", "/api-providers", "", 401},
		{"GET", "/api-protocols", "", 401},
		{"GET", "/api-connections", "", 401},
		{"POST", "/api-connections", `{}`, 401},
		{"GET", "/api-connections/1", "", 401},
		{"PUT", "/api-connections/1", `{}`, 401},
		{"DELETE", "/api-connections/1", "", 401},
		{"GET", "/chats/connections/1/models", "", 401},
		{"GET", "/chats", "", 401},
		{"POST", "/chats", `{}`, 401},
		{"DELETE", "/chats/1", "", 401},
		{"GET", "/chats/1/messages", "", 401},
		{"POST", "/chats/1/messages", `{}`, 401},
	} {
		t.Run(test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("expected %d, got %d: %s", test.status, response.Code, response.Body.String())
			}
		})
	}
	if _, exists := api.OpenAPI().Paths["/chats/connections/{id}/unlock"]; exists {
		t.Fatal("standalone unlock route should not be registered")
	}
	if api.OpenAPI().Components.SecuritySchemes["session"].Scheme != "bearer" {
		t.Error("missing OpenAPI bearer scheme")
	}
	if security := api.OpenAPI().Paths["/auth/login"].Post.Security; security == nil || len(security) != 0 {
		t.Error("login must explicitly opt out of authentication")
	}
}

func TestRouteAccess(t *testing.T) {
	for _, route := range []struct {
		name   string
		option func(*huma.Operation)
		// Anonymous, user, admin, and unknown role, respectively.
		statuses [4]int
	}{
		{name: "public", option: httpaccess.Public, statuses: [4]int{204, 204, 204, 204}},
		{name: "user", option: httpaccess.User, statuses: [4]int{401, 204, 204, 403}},
		{name: "admin", option: httpaccess.Admin, statuses: [4]int{401, 403, 204, 403}},
	} {
		for index, identity := range []struct {
			name, role    string
			authenticated bool
		}{
			{name: "anonymous"},
			{name: "user", role: "user", authenticated: true},
			{name: "admin", role: "admin", authenticated: true},
			{name: "unknown role", role: "unknown", authenticated: true},
		} {
			t.Run(route.name+"/"+identity.name, func(t *testing.T) {
				mux := http.NewServeMux()
				config := huma.DefaultConfig("Test", "1.0.0")
				config.CreateHooks = nil
				api := humago.New(mux, config)
				calls := 0
				configureSessionAuth(api, authenticateFunc(func(context.Context, string) (models.Principal, error) {
					calls++
					return models.Principal{SessionID: 42, Role: identity.role}, nil
				}))
				handled := false
				huma.Get(api, "/access", func(context.Context, *struct{}) (*struct{}, error) {
					handled = true
					return nil, nil
				}, route.option)
				request := httptest.NewRequest(http.MethodGet, "/access", nil)
				if identity.authenticated {
					request.Header.Set("Authorization", "Bearer token")
				}
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				wantStatus := route.statuses[index]
				if response.Code != wantStatus {
					t.Fatalf("expected %d, got %d: %s", wantStatus, response.Code, response.Body.String())
				}
				if handled != (wantStatus == http.StatusNoContent) {
					t.Error("handler executed incorrectly")
				}
				wantCalls := 0
				if route.name != "public" && identity.authenticated {
					wantCalls = 1
				}
				if calls != wantCalls {
					t.Errorf("expected %d auth calls, got %d", wantCalls, calls)
				}
			})
		}
	}
}

func TestAdminEndpointProtection(t *testing.T) {
	for _, route := range []struct{ method, path, body string }{
		{"DELETE", "/admin/users/0", ""},
		{"PUT", "/admin/users/0/role", `{"roleId":1}`},
		{"DELETE", "/admin/sessions/0", ""},
		{"GET", "/admin/roles", ""},
		{"GET", "/admin/users", ""},
		{"GET", "/admin/users/42/sessions", ""},
		{"POST", "/api-providers", `{}`},
	} {
		for _, role := range []string{"", "user", "unknown", "admin"} {
			// Admin reads are covered by handler tests with a repository. For this
			// middleware test, invalid mutation input proves access reaches validation.
			if role == "admin" && route.method == "GET" {
				continue
			}
			t.Run(route.method+route.path+role, func(t *testing.T) {
				mux := http.NewServeMux()
				config := huma.DefaultConfig("Test", "1")
				config.CreateHooks = nil
				api := humago.New(mux, config)
				configureSessionAuth(api, authenticateFunc(func(context.Context, string) (models.Principal, error) { return models.Principal{Role: role}, nil }))
				admin.RegisterRoutes(api, nil)
				req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
				req.Header.Set("Content-Type", "application/json")
				if role != "" {
					req.Header.Set("Authorization", "Bearer token")
				}
				res := httptest.NewRecorder()
				mux.ServeHTTP(res, req)
				want := 403
				if role == "" {
					want = 401
				}
				if role == "admin" {
					want = 422
				}
				if res.Code != want {
					t.Fatalf("want %d, got %d: %s", want, res.Code, res.Body.String())
				}
			})
		}
	}
}
