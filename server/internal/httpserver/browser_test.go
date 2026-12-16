package httpserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestBrowserAssets(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("dist/frontend/web", 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"web/index.html":  "<!doctype html><title>Stelis</title>",
		"web/stelis.wasm": "wasm",
		"web/worker.js":   "worker",
		"outside.txt":     "private",
	} {
		if err := os.WriteFile("dist/frontend/"+name, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	registerRoutes(newAPI(mux, "test"), "test", nil, nil, nil, nil)
	for _, tc := range []struct {
		path              string
		status            int
		body, contentType string
	}{
		{"/web", http.StatusTemporaryRedirect, "", ""},
		{"/web/", 200, "<!doctype html><title>Stelis</title>", "text/html"},
		{"/web/stelis.wasm", 200, "wasm", "application/wasm"},
		{"/web/worker.js", 200, "worker", ""},
		{"/web/outside.txt", 404, "", ""},
		{"/web/%2e%2e/outside.txt", 404, "", ""},
		{"/auth/session", 401, "", ""},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.status || tc.body != "" && w.Body.String() != tc.body || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.contentType) {
			t.Errorf("%s returned %d %v %q", tc.path, w.Code, w.Header(), w.Body.String())
		}
	}
}
