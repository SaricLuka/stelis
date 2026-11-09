package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func TestRegisterRejectsInvalidInput(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	RegisterRoutes(api, NewService(nil, 0))

	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"username":"ab","password":"password"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400, got %d: %s", response.Code, response.Body.String())
	}
}
