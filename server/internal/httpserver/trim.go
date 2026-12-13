package httpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// trimParams normalizes query values and JSON string values before Huma validates
// them. Keys, headers, paths, and non-JSON bodies are left unchanged.
func trimParams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeProblem(w, http.StatusBadRequest, "Invalid query parameters.")
			return
		}
		for _, values := range query {
			for i := range values {
				values[i] = strings.TrimSpace(values[i])
			}
		}
		r.URL.RawQuery = query.Encode()

		var contentType string
		if header := r.Header.Get("Content-Type"); header != "" {
			contentType, _, err = mime.ParseMediaType(header)
			if err != nil {
				writeProblem(w, http.StatusBadRequest, "Invalid Content-Type header.")
				return
			}
		}
		if r.Body != nil && (contentType == "" || contentType == "application/json" || strings.HasSuffix(contentType, "+json")) {
			// Match Huma's default body limit before buffering or decoding.
			body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024*1024))
			readErr = errors.Join(readErr, r.Body.Close())
			if readErr != nil {
				if _, ok := errors.AsType[*http.MaxBytesError](readErr); ok {
					writeProblem(w, http.StatusRequestEntityTooLarge, "Request body too large.")
				} else {
					writeProblem(w, http.StatusBadRequest, "Unable to read request body.")
				}
				return
			}
			// Let Huma report malformed JSON in its usual error format.
			if json.Valid(body) {
				var value any
				decoder := json.NewDecoder(bytes.NewReader(body))
				decoder.UseNumber()
				if err := decoder.Decode(&value); err != nil {
					writeProblem(w, http.StatusBadRequest, "Unable to decode request body.")
					return
				}
				body, err = json.Marshal(trimJSONStrings(value))
				if err != nil {
					writeProblem(w, http.StatusInternalServerError, "Unable to encode request body.")
					return
				}
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))
			r.Header.Set("Content-Length", strconv.Itoa(len(body)))
		}
		next.ServeHTTP(w, r)
	})
}

func trimJSONStrings(value any) any {
	switch value := value.(type) {
	case string:
		return strings.TrimSpace(value)
	case map[string]any:
		for key, item := range value {
			value[key] = trimJSONStrings(item)
		}
	case []any:
		for i, item := range value {
			value[i] = trimJSONStrings(item)
		}
	}
	return value
}
