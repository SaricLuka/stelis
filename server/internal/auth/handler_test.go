package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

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
		credentials Credentials
		messages    map[string][]string
	}{
		{"both fields", Credentials{Username: "ab", Password: "onlylowercase"}, map[string][]string{
			"body.username": {usernameShort}, "body.password": {uppercase, number, special},
		}},
		{"empty password", Credentials{Username: "alice"}, map[string][]string{
			"body.password": {lowercase, uppercase, number, special},
		}},
		{"spaces in username", Credentials{Username: " ab ", Password: "Ab1!"}, map[string][]string{"body.username": {usernameChars}}},
		{"long username", Credentials{Username: strings.Repeat("a", 33), Password: "Ab1!"}, map[string][]string{"body.username": {usernameLong}}},
		{"length and username character errors", Credentials{Username: strings.Repeat("界", 33), Password: "Ab1!"}, map[string][]string{"body.username": {usernameLong, usernameChars}}},
		{"null in username", Credentials{Username: "ali\x00ce", Password: "Ab1!"}, map[string][]string{"body.username": {usernameChars}}},
		{"missing lowercase", Credentials{Username: "alice", Password: "ABC1!"}, map[string][]string{"body.password": {lowercase}}},
		{"missing uppercase", Credentials{Username: "alice", Password: "abc1!"}, map[string][]string{"body.password": {uppercase}}},
		{"missing number", Credentials{Username: "alice", Password: "Abc!"}, map[string][]string{"body.password": {number}}},
		{"missing special", Credentials{Username: "alice", Password: "Abc1"}, map[string][]string{"body.password": {special}}},
		{"spaces are not special", Credentials{Username: "alice", Password: "Abc1 \t\u00a0"}, map[string][]string{"body.password": {special}}},
		{"password byte limit", Credentials{Username: "alice", Password: "Ab1!" + strings.Repeat("é", 35)}, map[string][]string{
			"body.password": {"Password must contain at most 72 bytes."},
		}},
		{"length and character errors", Credentials{Username: "alice", Password: strings.Repeat("a", 73)}, map[string][]string{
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
