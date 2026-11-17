package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type fakeRepository struct {
	calls      int
	err        error
	id, roleID int64
	settings   contracts.ProviderSettings
	users      contracts.Users
	sessions   contracts.Sessions
}

func (r *fakeRepository) ListUsers(context.Context) (contracts.Users, error) {
	r.calls++
	if r.users == nil {
		return contracts.Users{}, r.err
	}
	return r.users, r.err
}
func (r *fakeRepository) ListSessions(_ context.Context, userID int64) (contracts.Sessions, error) {
	r.calls++
	r.id = userID
	if r.sessions == nil {
		return contracts.Sessions{}, r.err
	}
	return r.sessions, r.err
}
func (r *fakeRepository) DeleteUser(_ context.Context, id int64) error {
	r.calls++
	r.id = id
	return r.err
}
func (r *fakeRepository) DeleteSession(_ context.Context, id int64) error {
	r.calls++
	r.id = id
	return r.err
}
func (r *fakeRepository) ChangeRole(_ context.Context, id, roleID int64) error {
	r.calls++
	r.id = id
	r.roleID = roleID
	return r.err
}
func (r *fakeRepository) ListRoles(context.Context) (contracts.Roles, error) {
	r.calls++
	return contracts.Roles{}, r.err
}
func (r *fakeRepository) CreateProvider(_ context.Context, settings contracts.ProviderSettings) (models.Provider, error) {
	r.calls++
	r.settings = settings
	return models.Provider{ID: 7, Name: settings.Name, BaseURL: settings.BaseURL, ProtocolID: settings.ProtocolID}, r.err
}

func TestAdminHandlers(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body string
		err                      error
		status, calls            int
	}{
		{"delete user", "DELETE", "/admin/users/42", "", nil, 204, 1},
		{"missing user", "DELETE", "/admin/users/42", "", ErrNotFound, 404, 1},
		{"revoke session", "DELETE", "/admin/sessions/42", "", nil, 204, 1},
		{"missing session", "DELETE", "/admin/sessions/42", "", ErrNotFound, 404, 1},
		{"change role", "PUT", "/admin/users/42/role", `{"roleId":2}`, nil, 204, 1},
		{"missing role", "PUT", "/admin/users/42/role", `{"roleId":2}`, ErrRoleNotFound, 422, 1},
		{"missing role target", "PUT", "/admin/users/42/role", `{"roleId":2}`, ErrNotFound, 404, 1},
		{"invalid role", "PUT", "/admin/users/42/role", `{"roleId":0}`, nil, 422, 0},
		{"missing role field", "PUT", "/admin/users/42/role", `{}`, nil, 422, 0},
		{"invalid id", "DELETE", "/admin/users/0", "", nil, 422, 0},
		{"list users", "GET", "/admin/users", "", nil, 200, 1},
		{"invalid session user", "GET", "/admin/users/0/sessions", "", nil, 422, 0},
		{"negative session user", "GET", "/admin/users/-1/sessions", "", nil, 422, 0},
		{"unscoped sessions unavailable", "GET", "/admin/sessions", "", nil, 404, 0},
		{"list sessions", "GET", "/admin/users/42/sessions", "", nil, 200, 1},
		{"users failure", "GET", "/admin/users", "", errors.New("private database error"), 500, 1},
		{"sessions failure", "GET", "/admin/users/42/sessions", "", errors.New("private database error"), 500, 1},
		{"list roles", "GET", "/admin/roles", "", nil, 200, 1},
		{"create provider", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1","protocolId":2}`, nil, 201, 1},
		{"create openai provider", "POST", "/api-providers", `{"name":"Other brand","baseUrl":"https://example.com/v1","protocolId":1}`, nil, 201, 1},
		{"create gemini provider", "POST", "/api-providers", `{"name":"Other brand","baseUrl":"https://example.com/v1beta","protocolId":3}`, nil, 201, 1},
		{"duplicate provider", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1","protocolId":2}`, ErrProviderExists, 409, 1},
		{"invalid URL", "POST", "/api-providers", `{"name":"Test","baseUrl":"file:///etc/passwd","protocolId":2}`, nil, 422, 0},
		{"invalid name", "POST", "/api-providers", `{"name":" ","baseUrl":"https://example.com/v1","protocolId":2}`, nil, 422, 0},
		{"missing protocol", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1"}`, nil, 422, 0},
		{"unknown protocol", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1","protocolId":999}`, ErrProtocolNotFound, 422, 1},
		{"invalid protocol", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1","protocolId":0}`, nil, 422, 0},
		{"name selector rejected", "POST", "/api-providers", `{"name":"Test","baseUrl":"https://example.com/v1","protocolId":2,"implementation":"anthropic"}`, nil, 422, 0},
		{"database failure", "GET", "/admin/roles", "", errors.New("private database error"), 500, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{err: tc.err}
			mux := http.NewServeMux()
			config := huma.DefaultConfig("Test", "1")
			config.CreateHooks = nil
			api := humago.New(mux, config)
			RegisterRoutes(api, repo)
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("want %d, got %d: %s", tc.status, res.Code, res.Body.String())
			}
			if repo.calls != tc.calls {
				t.Fatalf("want %d calls, got %d", tc.calls, repo.calls)
			}
			if repo.calls > 0 && strings.Contains(tc.path, "42") && repo.id != 42 {
				t.Fatal("wrong target ID")
			}
			if tc.name == "change role" && repo.roleID != 2 {
				t.Fatal("wrong role ID")
			}
			if tc.name == "create provider" && (repo.settings.Name != "Test" || repo.settings.ProtocolID != 2 || !strings.Contains(res.Body.String(), `"protocolId":2`) || !strings.Contains(res.Body.String(), `"id":7`)) {
				t.Fatal("incorrect provider response")
			}
			if strings.HasPrefix(tc.name, "list ") && strings.TrimSpace(res.Body.String()) != "[]" {
				t.Fatal("expected empty array")
			}
			if tc.status == 204 && res.Body.Len() != 0 {
				t.Fatal("expected no body")
			}
			if strings.Contains(res.Body.String(), "private database error") {
				t.Fatal("leaked database error")
			}
		})
	}
}

func TestListMetadata(t *testing.T) {
	repo := &fakeRepository{
		users:    contracts.Users{{ID: 42, Username: "alice", RoleID: 2, PasswordHash: "private-password-hash"}},
		sessions: contracts.Sessions{{ID: 7, UserID: 42, TokenHash: []byte("private-token-hash")}},
	}
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	RegisterRoutes(api, repo)
	for _, tc := range []struct {
		path   string
		fields []string
	}{
		{"/admin/users", []string{"id", "username", "roleId", "createdAt", "updatedAt"}},
		{"/admin/users/42/sessions", []string{"id", "userId", "expiresAt", "createdAt", "updatedAt"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, httptest.NewRequest("GET", tc.path, nil))
			if res.Code != 200 {
				t.Fatalf("HTTP %d: %s", res.Code, res.Body.String())
			}
			var body []map[string]any
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if len(body) != 1 || len(body[0]) != len(tc.fields) {
				t.Fatalf("unexpected metadata: %s", res.Body.String())
			}
			for _, field := range tc.fields {
				if _, ok := body[0][field]; !ok {
					t.Errorf("missing %s", field)
				}
			}
			if strings.Contains(res.Body.String(), "private-") {
				t.Fatal("exposed credential")
			}
		})
	}
}

func TestProviderProtocolIDInOpenAPI(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	RegisterRoutes(api, &fakeRepository{})
	schema := api.OpenAPI().Components.Schemas.Map()["ProviderSettings"]
	if schema == nil {
		t.Fatal("provider settings schema missing")
	}
	field := schema.Properties["protocolId"]
	if field == nil || field.Type != "integer" || len(field.Enum) != 0 {
		t.Fatal("protocol should be selected by catalog ID")
	}
	if _, exists := schema.Properties["implementation"]; exists {
		t.Fatal("name-based protocol selection still exposed")
	}
	required := false
	for _, name := range schema.Required {
		if name == "protocolId" {
			required = true
		}
	}
	if !required {
		t.Fatal("protocolId is not required in OpenAPI")
	}
}
