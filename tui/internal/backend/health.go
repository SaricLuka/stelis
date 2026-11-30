package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
)

// DefaultURL is the local Stelis backend address.
const DefaultURL = "http://127.0.0.1:3611"

// CheckHealth returns the version reported by the backend.
func CheckHealth(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, DefaultURL+"/health", nil)
	if err != nil {
		return "", errors.New("Unable to create the health request.")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", errors.New("Could not reach the server at " + DefaultURL + ".")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Health check failed (HTTP %d).", response.StatusCode)
	}

	var body contracts.Health
	if err := json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&body); err != nil {
		return "", errors.New("The server returned an invalid health response.")
	}
	if body.Version == "" {
		return "", errors.New("The server returned an invalid version.")
	}
	return body.Version, nil
}
