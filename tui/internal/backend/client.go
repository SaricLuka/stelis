package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/SaricLuka/stelis/tui/internal/components"
)

// DefaultURL is provided by the embedding page in browser builds.
func DefaultURL() string {
	if runtime.GOOS == "js" {
		return os.Getenv("STELIS_WEB_API_URL")
	}
	return "http://127.0.0.1:3611"
}

const requestTimeout = 5 * time.Second

// ErrUnauthorized means the backend rejected the credentials or session.
var ErrUnauthorized = errors.New("the server rejected authentication")

type responseStatusError struct {
	status          int
	bearerChallenge bool
	problemType     string
	message         string
}

func (err responseStatusError) Error() string {
	if err.message != "" {
		return err.message
	}
	if reason := http.StatusText(err.status); reason != "" {
		return fmt.Sprintf("the server returned HTTP %d (%s)", err.status, reason)
	}
	return fmt.Sprintf("the server returned HTTP %d", err.status)
}

func (err responseStatusError) Is(target error) bool {
	return target == ErrUnauthorized && err.status == http.StatusUnauthorized
}

func readResponseError(resp *http.Response) error {
	result := responseStatusError{
		status:          resp.StatusCode,
		bearerChallenge: strings.EqualFold(resp.Header.Get("WWW-Authenticate"), "Bearer"),
	}
	var problem struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	// Use only public problem fields. Validation values and arbitrary response
	// bodies can contain credentials or other request data.
	if json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&problem) == nil {
		result.problemType = problem.Type
		var messages []string
		for _, issue := range problem.Errors {
			message := components.TerminalLine(issue.Message)
			if message != "" && !slices.Contains(messages, message) {
				messages = append(messages, message)
			}
		}
		result.message = strings.Join(messages, " ")
		if result.message == "" {
			result.message = components.TerminalLine(problem.Detail)
		}
		if result.message == "" {
			result.message = components.TerminalLine(problem.Title)
		}
	}
	if result.message == "" && result.status == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	return result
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
	return c.sendJSON(ctx, timeout, http.MethodPost, path, token, input, wantStatus, output)
}

func (c Client) sendJSON(ctx context.Context, timeout time.Duration, method, path, token string, input any, wantStatus int, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return errors.New("unable to prepare the request body")
	}
	return c.requestWithTimeout(ctx, timeout, method, path, token, bytes.NewReader(body), wantStatus, output)
}

func (c Client) requestWithTimeout(ctx context.Context, timeout time.Duration, method, path, token string, body io.Reader, wantStatus int, output any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return errors.New("unable to prepare the request")
	}
	if runtime.GOOS == "js" {
		// Fetch handles redirects before Go can apply CheckRedirect.
		req.Header.Set("js.fetch:redirect", "error")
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

	if resp.StatusCode != wantStatus {
		return readResponseError(resp)
	}
	if output == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return errors.New("the server returned an invalid response")
	}
	return nil
}
