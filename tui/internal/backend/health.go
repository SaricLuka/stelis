package backend

import (
	"context"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
)

// CheckHealth returns the version reported by a healthy backend.
func (c Client) CheckHealth(ctx context.Context) (string, error) {
	var body contracts.Health
	if err := c.request(ctx, http.MethodGet, "/health", "", nil, http.StatusOK, &body); err != nil {
		return "", err
	}
	return body.Version, nil
}
