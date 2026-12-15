package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/server/internal/config"
)

func TestStaticOpenAPIMatchesServer(t *testing.T) {
	mux := http.NewServeMux()
	registerRoutes(newAPI(mux, "test"), "test", nil, nil, nil, nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))

	schema, err := json.Marshal(OpenAPI("test"))
	if err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), schema) {
		t.Fatal("generated documentation differs from GET /openapi.json")
	}
}

func TestRunCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, config.ServerConfig{Host: "127.0.0.1", Port: 0}, "test", nil, nil, nil, nil)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}

func TestRunListenerFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	if err := Run(context.Background(), config.ServerConfig{Host: "127.0.0.1", Port: port}, "test", nil, nil, nil, nil); err == nil {
		t.Fatal("expected an error for an occupied port")
	}
}
