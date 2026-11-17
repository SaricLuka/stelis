package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/danielgtaylor/huma/v2"
)

func TestRecoverPanics(t *testing.T) {
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	for _, format := range []string{"ecs", "text"} {
		t.Run(format, func(t *testing.T) {
			var logs bytes.Buffer
			logger, err := logging.NewWithFormat(&logs, slog.LevelInfo, format)
			if err != nil {
				t.Fatal(err)
			}
			slog.SetDefault(logger)
			handler := logRequests(recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("unexpected nil pointer") })))
			request := httptest.NewRequest(http.MethodPost, "/test?token=private-query", strings.NewReader("private-body"))
			request.Header.Set("Authorization", "Bearer private-token")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != 500 || response.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("unexpected panic response: %d %s", response.Code, response.Body.String())
			}
			var body huma.ErrorModel
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Status != 500 || body.Detail != "Unable to process request." {
				t.Fatal("invalid error response", err)
			}
			if strings.Contains(response.Body.String(), "nil pointer") {
				t.Fatal("panic details exposed in HTTP response")
			}
			for _, want := range []string{"HTTP handler panicked", "unexpected nil pointer", "recovery_test.go", "/test", "POST"} {
				if !strings.Contains(logs.String(), want) {
					t.Errorf("missing diagnostic %q", want)
				}
			}
			for _, secret := range []string{"private-query", "private-body", "private-token"} {
				if strings.Contains(logs.String(), secret) {
					t.Errorf("logged request secret %q", secret)
				}
			}
		})
	}
}

func TestRecoverPanicsLeavesNormalResponsesAlone(t *testing.T) {
	response := httptest.NewRecorder()
	recoverPanics(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	})).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	if response.Code != 201 || response.Body.String() != "created" {
		t.Fatal("normal response changed")
	}
}

func TestRecoverPanicsAbortsPartialResponses(t *testing.T) {
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	var logs bytes.Buffer
	slog.SetDefault(logging.New(&logs, slog.LevelInfo))
	response := httptest.NewRecorder()
	defer func() {
		if failure := recover(); failure != http.ErrAbortHandler {
			t.Fatalf("expected response abort, got %v", failure)
		}
		if response.Code != 200 || response.Body.String() != "partial" {
			t.Fatal("panic response appended to partial output")
		}
		if !strings.Contains(logs.String(), "unexpected failure") {
			t.Fatal("partial response panic was not logged")
		}
	}()
	recoverPanics(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("partial"))
		panic("unexpected failure")
	})).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
}

func TestRecoverPanicsPreservesHTTPAbort(t *testing.T) {
	defer func() {
		if failure := recover(); failure != http.ErrAbortHandler {
			t.Fatalf("expected HTTP abort, got %v", failure)
		}
	}()
	recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
