package backend

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
)

func TestConnectionPasswordAndSessionErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer expired" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":"Invalid or expired session."}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":"Wrong account password."}`))
	}))
	defer server.Close()
	client := NewClient(server.URL)
	key := "api-key"
	settings := contracts.ConnectionSettings{Name: "Test", ProviderID: 1, Token: &key, Password: "Incorrect1!"}
	if _, err := client.CreateConnection(t.Context(), "valid", settings); err == nil || errors.Is(err, ErrUnauthorized) || err.Error() != "wrong account password" {
		t.Fatalf("password failure = %v", err)
	}
	if _, err := client.UpdateConnection(t.Context(), "expired", 2, settings); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expired session = %v", err)
	}
}
