package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/danielgtaylor/huma/v2"
)

// recoverPanics handles unexpected panics in the request goroutine. Normal Go
// errors are returned through handlers; they do not trigger panic recovery.
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := &loggingResponseWriter{ResponseWriter: w}
		defer func() {
			failure := recover()
			if failure == nil {
				return
			}
			if err, ok := failure.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(http.ErrAbortHandler)
			}
			slog.ErrorContext(r.Context(), "HTTP handler panicked",
				"http.request.method", r.Method,
				"url.path", r.URL.Path,
				"error", fmt.Errorf("%v", failure),
				"error.stack_trace", string(debug.Stack()),
			)
			// Once headers have been sent, abort instead of appending an error document
			// to a partial response or claiming to change its status.
			if response.status != 0 {
				panic(http.ErrAbortHandler)
			}
			response.Header().Set("Content-Type", "application/problem+json")
			response.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(response).Encode(&huma.ErrorModel{
				Title:  http.StatusText(http.StatusInternalServerError),
				Status: http.StatusInternalServerError,
				Detail: "Unable to process request.",
			})
		}()
		next.ServeHTTP(response, r)
	})
}
