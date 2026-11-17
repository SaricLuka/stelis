package apiconnection

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type testRepository struct {
	calls        int
	userID       int64
	id           int64
	connection   models.Connection
	replaceToken bool
	err          error
	empty        bool
}

func (r *testRepository) result(connection models.Connection) (models.Connection, error) {
	r.calls++
	r.userID, r.id, r.connection = connection.UserID, connection.ID, connection
	connection.HasToken = connection.TokenEncrypted != nil
	return connection, r.err
}

func (r *testRepository) Create(_ context.Context, connection models.Connection) (models.Connection, error) {
	connection.ID = 12
	return r.result(connection)
}

func (r *testRepository) Update(_ context.Context, connection models.Connection, replaceToken bool) (models.Connection, error) {
	r.replaceToken = replaceToken
	if !replaceToken && connection.ProviderID == r.connection.ProviderID {
		connection.TokenEncrypted = r.connection.TokenEncrypted
	}
	return r.result(connection)
}

func (r *testRepository) Get(_ context.Context, userID, id int64) (models.Connection, error) {
	return r.result(models.Connection{ID: id, UserID: userID, ProviderID: 3})
}

func (r *testRepository) List(_ context.Context, userID int64) ([]models.Connection, error) {
	c, err := r.result(models.Connection{ID: 12, UserID: userID, ProviderID: 3})
	if r.empty {
		return []models.Connection{}, err
	}
	return []models.Connection{c}, err
}

func (r *testRepository) Delete(_ context.Context, userID, id int64) error {
	_, err := r.result(models.Connection{ID: id, UserID: userID})
	return err
}

func (r *testRepository) ListProviders(context.Context) ([]models.Provider, error) {
	r.calls++
	if r.empty {
		return []models.Provider{}, r.err
	}
	return []models.Provider{{ID: 3, Name: "Example", BaseURL: "https://example.com/v1", ProtocolID: 1}}, r.err
}

func TestConnectionAPI(t *testing.T) {
	for _, test := range []struct {
		name, method, path, body string
		repositoryErr            error
		passwordErr              error
		verifyCalls              int
		status, calls            int
		empty                    bool
	}{
		{name: "create provider choice", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3}`, status: 201, calls: 1},
		{name: "create with key", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3,"token":"sk-test-secret","password":"Secret1!"}`, status: 201, calls: 1, verifyCalls: 1},
		{name: "replace key", method: "PUT", path: "/api-connections/12", body: `{"name":"Work","providerId":3,"token":"sk-test-secret","password":"Secret1!"}`, status: 200, calls: 1, verifyCalls: 1},
		{name: "remove key", method: "PUT", path: "/api-connections/12", body: `{"name":"Work","providerId":3,"token":""}`, status: 200, calls: 1},
		{name: "key needs password", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3,"token":"sk-test-secret"}`, status: 422},
		{name: "wrong password", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3,"token":"sk-test-secret","password":"Secret1!"}`, status: 401, passwordErr: auth.ErrInvalidCredentials, verifyCalls: 1},
		{name: "password lookup failure", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3,"token":"sk-test-secret","password":"Secret1!"}`, status: 500, passwordErr: errors.New("private database details"), verifyCalls: 1},
		{name: "invalid key", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3,"token":"sk-test-secret\u0000","password":"Secret1!"}`, status: 422},
		{name: "get", method: "GET", path: "/api-connections/12", status: 200, calls: 1},
		{name: "list", method: "GET", path: "/api-connections", status: 200, calls: 1},
		{name: "empty connections", method: "GET", path: "/api-connections", status: 200, calls: 1, empty: true},
		{name: "empty providers", method: "GET", path: "/api-providers", status: 200, calls: 1, empty: true},
		{name: "protocols", method: "GET", path: "/api-protocols", status: 200, calls: 1},
		{name: "empty protocols", method: "GET", path: "/api-protocols", status: 200, calls: 1, empty: true},
		{name: "protocol lookup failure", method: "GET", path: "/api-protocols", repositoryErr: errors.New("private database details"), status: 500, calls: 1},
		{name: "providers", method: "GET", path: "/api-providers", status: 200, calls: 1},
		{name: "update", method: "PUT", path: "/api-connections/12", body: `{"name":"Work","providerId":3}`, status: 200, calls: 1},
		{name: "delete", method: "DELETE", path: "/api-connections/12", status: 204, calls: 1},
		{name: "missing provider", method: "POST", path: "/api-connections", body: `{"name":"Work"}`, status: 422},
		{name: "invalid name", method: "POST", path: "/api-connections", body: `{"name":" ","providerId":3}`, status: 422},
		{name: "URL rejected", method: "PUT", path: "/api-connections/12", body: `{"name":"Work","providerId":3,"baseUrl":"https://example.com"}`, status: 422},
		{name: "invalid provider ID", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":-1}`, status: 422},
		{name: "unknown provider", method: "POST", path: "/api-connections", body: `{"name":"Work","providerId":3}`, repositoryErr: ErrProviderNotFound, status: 422, calls: 1},
		{name: "not owned get", method: "GET", path: "/api-connections/12", repositoryErr: ErrNotFound, status: 404, calls: 1},
		{name: "not owned update", method: "PUT", path: "/api-connections/12", body: `{"name":"Work","providerId":3}`, repositoryErr: ErrNotFound, status: 404, calls: 1},
		{name: "not owned delete", method: "DELETE", path: "/api-connections/12", repositoryErr: ErrNotFound, status: 404, calls: 1},
		{name: "database failure", method: "GET", path: "/api-connections", repositoryErr: errors.New("private database details"), status: 500, calls: 1},
		{name: "invalid path", method: "GET", path: "/api-connections/0", status: 422},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := &testRepository{err: test.repositoryErr, empty: test.empty}
			mux := http.NewServeMux()
			config := huma.DefaultConfig("Test", "test")
			config.CreateHooks = nil
			verifyCalls := 0
			verifier := passwordVerifierFunc(func(ctx context.Context, userID int64, password string) error {
				verifyCalls++
				if userID != 42 || password != "Secret1!" {
					t.Error("password verification used wrong account or password")
				}
				return test.passwordErr
			})
			service := &Service{repository: repository, passwords: verifier}
			defer service.Close()
			RegisterRoutes(humago.New(mux, config), service)
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			request = request.WithContext(auth.WithPrincipal(request.Context(), models.Principal{UserID: 42, SessionID: 7, Role: "user", ExpiresAt: time.Now().Add(24 * time.Hour)}))
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("got %d, want %d: %s", response.Code, test.status, response.Body.String())
			}
			if test.status == 200 || test.status == 201 {
				var items []json.RawMessage
				if err := json.Unmarshal(response.Body.Bytes(), &items); err != nil {
					t.Fatalf("expected a JSON array: %s", response.Body.String())
				}
				wantItems := 1
				if test.empty {
					wantItems = 0
				}
				if items == nil || len(items) != wantItems {
					t.Errorf("expected array with %d items, got %s", wantItems, response.Body.String())
				}
			}
			if repository.calls != test.calls {
				t.Fatalf("got %d calls, want %d", repository.calls, test.calls)
			}
			if repository.calls > 0 && test.path != "/api-providers" && test.path != "/api-protocols" && repository.userID != 42 {
				t.Errorf("wrong owner: %d", repository.userID)
			}
			if repository.calls > 0 && strings.HasSuffix(test.path, "/12") && repository.id != 12 {
				t.Errorf("wrong ID: %d", repository.id)
			}
			if test.name == "create provider choice" && repository.connection.ProviderID != 3 {
				t.Error("provider choice not passed through")
			}
			if verifyCalls != test.verifyCalls {
				t.Errorf("got %d verifications, want %d", verifyCalls, test.verifyCalls)
			}
			if test.name == "create with key" || test.name == "replace key" {
				encrypted := repository.connection.TokenEncrypted
				service.credentials.mu.Lock()
				session := service.credentials.sessions[7]
				var cached string
				if session != nil {
					cached = string(session.keys[12].token)
				}
				service.credentials.mu.Unlock()
				if cached != "sk-test-secret" {
					t.Fatal("saved key not available in request session")
				}
				if encrypted == nil || *encrypted == "sk-test-secret" {
					t.Fatal("repository did not receive an encrypted key")
				}
			}
			if test.name == "remove key" && (!repository.replaceToken || repository.connection.TokenEncrypted != nil) {
				t.Error("key removal not passed to repository")
			}
			if test.name == "update" && repository.replaceToken {
				t.Error("metadata update must preserve key")
			}
			for _, secret := range []string{"encrypted-secret", "tokenEncrypted", "token_encrypted", "private database details", "sk-test-secret", "Secret1!"} {
				if strings.Contains(response.Body.String(), secret) {
					t.Errorf("response exposes %s", secret)
				}
			}
		})
	}
}

type passwordVerifierFunc func(context.Context, int64, string) error

func (f passwordVerifierFunc) VerifyPassword(ctx context.Context, userID int64, password string) error {
	return f(ctx, userID, password)
}

func (r *testRepository) Credential(_ context.Context, userID, id int64) (RuntimeConnection, error) {
	r.userID, r.id = userID, id
	return RuntimeConnection{}, r.err
}

func (r *testRepository) ListProtocols(context.Context) ([]models.Protocol, error) {
	r.calls++
	if r.empty {
		return []models.Protocol{}, r.err
	}
	return []models.Protocol{{ID: 1, Name: models.ProtocolOpenAI}}, r.err
}
