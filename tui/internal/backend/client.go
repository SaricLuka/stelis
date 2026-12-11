package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultURL is the local Stelis backend address.
const DefaultURL = "http://127.0.0.1:3611"

const requestTimeout = 5 * time.Second

// ErrUnauthorized means the backend rejected the credentials or session.
var ErrUnauthorized = errors.New("the server rejected authentication")

type responseStatusError int

func (err responseStatusError) Error() string {
	return fmt.Sprintf("the server returned HTTP %d", int(err))
}

// Client sends requests to the Stelis backend.
type Client struct {
	baseURL string
}

var httpClient = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error {
		// Keep credentials and session tokens on the configured backend.
		return http.ErrUseLastResponse
	},
}

// NewClient creates a client for the given backend URL.
func NewClient(baseURL string) Client {
	return Client{baseURL: baseURL}
}

func (c Client) request(ctx context.Context, method, path, token string, wantStatus int, output any) error {
	return c.requestWithTimeout(ctx, requestTimeout, method, path, token, nil, wantStatus, output)
}

func (c Client) postJSON(ctx context.Context, timeout time.Duration, path, token string, input any, wantStatus int, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return errors.New("unable to prepare the request body")
	}
	return c.requestWithTimeout(ctx, timeout, http.MethodPost, path, token, bytes.NewReader(body), wantStatus, output)
}

func (c Client) requestWithTimeout(ctx context.Context, timeout time.Duration, method, path, token string, body io.Reader, wantStatus int, output any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return errors.New("unable to prepare the request")
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return errors.New("could not reach the server or the request timed out")
	}
	defer func() {
		// Keep the request result independent of response cleanup.
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode != wantStatus {
		// Response bodies can contain details that should never appear in the terminal.
		return responseStatusError(resp.StatusCode)
	}
	if output == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return errors.New("the server returned an invalid response")
	}
	return nil
}
