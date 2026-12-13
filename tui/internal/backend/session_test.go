package backend

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
)

func TestSessionRequests(t *testing.T) {
	credentials := contracts.Credentials{Username: "alex", Password: "GoodPassword1!"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/login" && r.Header.Get("Authorization") != "Bearer sample-token" {
			t.Error("missing bearer session on authenticated request")
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /auth/login":
			var body contracts.Credentials
			if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") != "" {
				t.Error("incorrect login headers")
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body != credentials {
				t.Error("login request did not contain the shared credentials payload")
			}
			io.WriteString(w, `{"sessionToken":"sample-token"}`)
		case "GET /chats":
			if r.URL.Query().Get("limit") != "50" {
				t.Error("missing page size")
			}
			switch r.URL.Query().Get("before") {
			case "":
				page := make(contracts.Chats, chatPageSize)
				for i := range page {
					page[i].ID = int64(chatPageSize + 1 - i)
				}
				json.NewEncoder(w).Encode(page)
			case "2":
				json.NewEncoder(w).Encode(contracts.Chats{{ID: 1, Title: "Saved chat"}})
			default:
				t.Error("unexpected pagination cursor")
			}
		case "POST /auth/logout":
			body, err := io.ReadAll(r.Body)
			if err != nil || len(body) != 0 {
				t.Error("logout request must have an empty body")
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL)
	ctx := t.Context()
	token, err := client.Login(ctx, credentials)
	if err != nil || token.SessionToken != "sample-token" {
		t.Fatalf("login did not return the session: %v", err)
	}
	chats, err := client.ListChats(ctx, token.SessionToken)
	if err != nil || len(chats) != chatPageSize+1 || chats[chatPageSize].Title != "Saved chat" {
		t.Fatalf("expected both pages in order, got %d chats: %v", len(chats), err)
	}
	if err := client.Logout(ctx, token.SessionToken); err != nil {
		t.Fatal(err)
	}
}

func TestLoginResponseFailures(t *testing.T) {
	const privateBody = "untrusted-password-value"
	tests := []struct {
		name, body, message string
		status              int
	}{
		{name: "unauthorized", status: 401, body: privateBody},
		{name: "unauthorized problem", status: 401, body: `{"detail":"Wrong username or password."}`, message: "Wrong username or password."},
		{name: "validation failure", status: 422, body: privateBody},
		{name: "server failure", status: 500, body: privateBody},
		{name: "redirect", status: 307},
		{name: "missing token", status: 200, body: `{}`},
		{name: "malformed response", status: 200, body: privateBody},
		{name: "invalid token", status: 200, body: `{"sessionToken":"token\n"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/auth/login" {
					t.Error("credential request followed a redirect")
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Location", "/redirect-target")
				w.WriteHeader(test.status)
				io.WriteString(w, test.body)
			}))
			defer server.Close()

			token, err := NewClient(server.URL).Login(t.Context(), contracts.Credentials{Password: privateBody})
			if err == nil || token.SessionToken != "" || strings.Contains(err.Error(), privateBody) {
				t.Fatal("expected a safe error and an empty token")
			}
			if errors.Is(err, ErrUnauthorized) != (test.status == http.StatusUnauthorized) {
				t.Errorf("unexpected authentication error for HTTP %d: %v", test.status, err)
			}
			if test.message != "" && err.Error() != test.message {
				t.Errorf("error message = %q, want %q", err.Error(), test.message)
			}
		})
	}
}

func TestListChatsRejectsObjectResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{}`)
	}))
	defer server.Close()

	if _, err := NewClient(server.URL).ListChats(t.Context(), "sample-token"); err == nil {
		t.Fatal("expected an error for an object instead of a chat array")
	}
}
