package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type logoutRepository struct {
	authRepository
	deleteSession func(context.Context, int64) error
}

func (r logoutRepository) DeleteSession(ctx context.Context, sessionID int64) error {
	return r.deleteSession(ctx, sessionID)
}

func TestLogout(t *testing.T) {
	for _, test := range []struct {
		name          string
		authenticated bool
		repositoryErr error
		wantStatus    int
	}{
		{name: "missing principal", wantStatus: http.StatusUnauthorized},
		{name: "success", authenticated: true, wantStatus: http.StatusNoContent},
		{name: "database failure", authenticated: true, repositoryErr: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			repository := logoutRepository{deleteSession: func(ctx context.Context, sessionID int64) error {
				calls++
				if sessionID != 42 {
					t.Errorf("expected session 42, got %d", sessionID)
				}
				if principal, ok := PrincipalFromContext(ctx); !ok || principal.SessionID != sessionID {
					t.Error("request context not passed to repository")
				}
				return test.repositoryErr
			}}
			mux := http.NewServeMux()
			config := huma.DefaultConfig("Test", "1.0.0")
			config.CreateHooks = nil
			api := humago.New(mux, config)
			RegisterRoutes(api, &Service{repository: repository})
			request := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
			if test.authenticated {
				request = request.WithContext(WithPrincipal(request.Context(), models.Principal{SessionID: 42}))
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("expected HTTP %d, got %d: %s", test.wantStatus, response.Code, response.Body.String())
			}
			if test.wantStatus == http.StatusNoContent && response.Body.Len() != 0 {
				t.Error("expected empty response")
			}
			if strings.Contains(response.Body.String(), "database unavailable") {
				t.Error("response exposes database details")
			}
			wantCalls := 0
			if test.authenticated {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Errorf("expected %d repository calls, got %d", wantCalls, calls)
			}
		})
	}
}

func TestAuthRejectsInvalidInput(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	// Invalid requests must be rejected before a repository is needed.
	RegisterRoutes(api, NewService(nil, 0))

	lowercase := "Password must contain at least one lowercase letter (a-z)."
	uppercase := "Password must contain at least one uppercase letter (A-Z)."
	number := "Password must contain at least one number (0-9)."
	special := "Password must contain at least one special character (punctuation or symbol)."
	usernameShort := "Username must contain at least 3 characters."
	usernameLong := "Username must contain at most 32 characters."
	usernameChars := "Username must contain only letters, numbers, underscores, or hyphens."
	for _, test := range []struct {
		name        string
		credentials contracts.Credentials
		messages    map[string][]string
	}{
		{"both fields", contracts.Credentials{Username: "ab", Password: "onlylowercase"}, map[string][]string{
			"body.username": {usernameShort}, "body.password": {uppercase, number, special},
		}},
		{"empty password", contracts.Credentials{Username: "alice"}, map[string][]string{
			"body.password": {lowercase, uppercase, number, special},
		}},
		{"spaces in username", contracts.Credentials{Username: " ab ", Password: "Ab1!"}, map[string][]string{"body.username": {usernameChars}}},
		{"long username", contracts.Credentials{Username: strings.Repeat("a", 33), Password: "Ab1!"}, map[string][]string{"body.username": {usernameLong}}},
		{"length and username character errors", contracts.Credentials{Username: strings.Repeat("界", 33), Password: "Ab1!"}, map[string][]string{"body.username": {usernameLong, usernameChars}}},
		{"null in username", contracts.Credentials{Username: "ali\x00ce", Password: "Ab1!"}, map[string][]string{"body.username": {usernameChars}}},
		{"missing lowercase", contracts.Credentials{Username: "alice", Password: "ABC1!"}, map[string][]string{"body.password": {lowercase}}},
		{"missing uppercase", contracts.Credentials{Username: "alice", Password: "abc1!"}, map[string][]string{"body.password": {uppercase}}},
		{"missing number", contracts.Credentials{Username: "alice", Password: "Abc!"}, map[string][]string{"body.password": {number}}},
		{"missing special", contracts.Credentials{Username: "alice", Password: "Abc1"}, map[string][]string{"body.password": {special}}},
		{"spaces are not special", contracts.Credentials{Username: "alice", Password: "Abc1 \t\u00a0"}, map[string][]string{"body.password": {special}}},
		{"password byte limit", contracts.Credentials{Username: "alice", Password: "Ab1!" + strings.Repeat("é", 35)}, map[string][]string{
			"body.password": {"Password must contain at most 72 bytes."},
		}},
		{"length and character errors", contracts.Credentials{Username: "alice", Password: strings.Repeat("a", 73)}, map[string][]string{
			"body.password": {"Password must contain at most 72 bytes.", uppercase, number, special},
		}},
	} {
		for _, endpoint := range []string{"/auth/register", "/auth/login"} {
			t.Run(endpoint+"/"+test.name, func(t *testing.T) {
				body, err := json.Marshal(test.credentials)
				if err != nil {
					t.Fatal(err)
				}
				request := httptest.NewRequest(http.MethodPost, endpoint, strings.NewReader(string(body)))
				request.Header.Set("Content-Type", "application/json")
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				if response.Code != http.StatusUnprocessableEntity {
					t.Fatalf("expected HTTP 422, got %d: %s", response.Code, response.Body.String())
				}
				var result huma.ErrorModel
				if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				got := map[string][]string{}
				for _, detail := range result.Errors {
					got[detail.Location] = append(got[detail.Location], detail.Message)
				}
				if !reflect.DeepEqual(got, test.messages) {
					t.Errorf("expected %v, got %v", test.messages, got)
				}
				if test.credentials.Password != "" && strings.Contains(response.Body.String(), test.credentials.Password) {
					t.Error("validation response contains password")
				}
			})
		}
	}
}

func TestRegisterRejectsMissingFields(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	RegisterRoutes(api, NewService(nil, 0))
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"password":"Secret1!"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected HTTP 422, got %d: %s", response.Code, response.Body.String())
	}
	var result huma.ErrorModel
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	for _, detail := range result.Errors {
		fields[detail.Message] = true
	}
	if !fields["expected required property username to be present"] {
		t.Fatalf("expected error for missing username: %s", response.Body.String())
	}
}

func TestSessionInfo(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	RegisterRoutes(humago.New(mux, config), nil)
	for _, role := range []string{"user", "admin"} {
		principal := models.Principal{SessionID: 42, UserID: 7, Role: role}
		request := httptest.NewRequestWithContext(WithPrincipal(t.Context(), principal), http.MethodGet, "/auth/session", nil)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		var got contracts.SessionInfo
		want := contracts.SessionInfo{SessionID: 42, UserID: 7, Role: role}
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &got) != nil || got != want {
			t.Fatalf("session for %s: %d %s", role, response.Code, response.Body.String())
		}
	}
}
