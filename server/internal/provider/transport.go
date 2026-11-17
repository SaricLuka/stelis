package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type transport struct{ http *http.Client }

// request shares HTTP/JSON handling while each protocol supplies its own headers.
// Provider error bodies and transport errors are discarded because they may
// contain credentials, prompts, or request URLs.
func (t *transport) request(ctx context.Context, baseURL, method, path string, headers http.Header, body, output any) (resultErr error) {
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return ErrUpstream
		}
	}
	endpoint := strings.TrimRight(baseURL, "/") + path
	request, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(data))
	if err != nil {
		return ErrUpstream
	}
	request.Header = headers
	request.Header.Set("Content-Type", "application/json")
	response, err := t.http.Do(request)
	if err != nil {
		return ErrUpstream
	}
	defer func() {
		if err := response.Body.Close(); err != nil && resultErr == nil {
			resultErr = ErrUpstream
		}
	}()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ErrUpstream
	}
	if err := json.NewDecoder(response.Body).Decode(output); err != nil {
		return ErrUpstream
	}
	return nil
}
