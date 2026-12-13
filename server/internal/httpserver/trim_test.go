package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func TestTrimParams(t *testing.T) {
	handler := trimParams(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query()["name"]; len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
			t.Errorf("unexpected query values: %v", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		want := `{" key ":"value","nested":["item",{"password":"Ab1!"}],"number":9007199254740993,"null":null,"bool":true}`
		var gotJSON, wantJSON any
		decoder := json.NewDecoder(strings.NewReader(string(body)))
		decoder.UseNumber()
		if err := decoder.Decode(&gotJSON); err != nil {
			t.Fatal(err)
		}
		decoder = json.NewDecoder(strings.NewReader(want))
		decoder.UseNumber()
		if err := decoder.Decode(&wantJSON); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(gotJSON, wantJSON) {
			t.Errorf("unexpected body: %s", body)
		}
		if r.ContentLength != int64(len(body)) {
			t.Error("incorrect normalized content length")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodPost, "/?name=%20alice%20&name=%09bob%09", strings.NewReader(`{" key ":" value ","nested":[" item ",{"password":" \tAb1!\n "}],"number":9007199254740993,"null":null,"bool":true}`))
	request.Header.Set("Content-Type", "application/json; charset=utf-8")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}

func TestTrimParamsRejectsMalformedMetadata(t *testing.T) {
	for _, test := range []struct {
		name, query, contentType, detail string
	}{
		{"query escape", "name=%zz", "application/json", "Invalid query parameters."},
		{"query separator", "name=alice;other=bob", "application/json", "Invalid query parameters."},
		{"content type", "", "application/json; broken", "Invalid Content-Type header."},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := trimParams(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Fatal("invalid request reached handler")
			}))
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`))
			request.URL.RawQuery = test.query
			request.Header.Set("Content-Type", test.contentType)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected HTTP 400, got %d", response.Code)
			}
			var problem huma.ErrorModel
			if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil ||
				problem.Status != response.Code || problem.Detail != test.detail {
				t.Fatalf("expected a problem with detail %q, got %s", test.detail, response.Body.String())
			}
		})
	}
}

type failingRequestBody struct {
	io.Reader
	closeErr error
	closed   bool
}

func (b *failingRequestBody) Close() error {
	b.closed = true
	return b.closeErr
}

func TestTrimParamsHandlesBodyErrors(t *testing.T) {
	failure := errors.New("sensitive request data")
	for _, test := range []struct {
		name     string
		reader   io.Reader
		closeErr error
		status   int
	}{
		{"read failure", iotest.ErrReader(failure), nil, http.StatusBadRequest},
		{"close failure", strings.NewReader(`{}`), failure, http.StatusBadRequest},
		{"read and close failure", iotest.ErrReader(failure), failure, http.StatusBadRequest},
		{"oversized and close failure", strings.NewReader(strings.Repeat(" ", 1024*1024+1)), failure, http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := trimParams(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Fatal("failed body reached handler")
			}))
			body := &failingRequestBody{Reader: test.reader, closeErr: test.closeErr}
			request := httptest.NewRequest(http.MethodPost, "/", nil)
			request.Body = body
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("expected HTTP %d, got %d", test.status, response.Code)
			}
			if !body.closed {
				t.Error("request body was not closed")
			}
			if strings.Contains(response.Body.String(), failure.Error()) {
				t.Error("response exposed underlying error details")
			}
		})
	}
}

func TestTrimParamsLeavesOtherBodiesAndInvalidJSONToHandler(t *testing.T) {
	for _, test := range []struct{ contentType, body string }{
		{"text/plain", " unchanged "},
		{"application/json", `{"invalid":`},
		{"application/json", `{} {}`},
		{"application/json", ""},
	} {
		handler := trimParams(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != test.body {
				t.Errorf("body changed: %q", body)
			}
		}))
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
		request.Header.Set("Content-Type", test.contentType)
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}
}

func TestTrimParamsRejectsOversizedBody(t *testing.T) {
	handler := trimParams(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("handler called") }))
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`"`+strings.Repeat(" ", 1024*1024)+`"`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected HTTP 413, got %d", response.Code)
	}
}

func TestTrimParamsRunsBeforeHumaValidation(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	huma.Post(api, "/test", func(_ context.Context, input *struct {
		Name string `query:"name" pattern:"^[a-z]+$"`
		Body struct {
			Username string `json:"username" pattern:"^[a-z]+$"`
		}
	}) (*struct{}, error) {
		if input.Name != "alice" || input.Body.Username != "bob" {
			t.Error("input not trimmed")
		}
		return nil, nil
	})
	request := httptest.NewRequest(http.MethodPost, "/test?name=%20alice%20", strings.NewReader(`{"username":" bob "}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	trimParams(mux).ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected HTTP 204, got %d: %s", response.Code, response.Body.String())
	}
	for _, body := range []string{`{"username":`, `{} {}`, ""} {
		request := httptest.NewRequest(http.MethodPost, "/test?name=alice", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		trimParams(mux).ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("expected Huma to reject malformed or missing JSON with HTTP 400, got %d: %s", response.Code, response.Body.String())
		}
	}
}
