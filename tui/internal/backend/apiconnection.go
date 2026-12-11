package backend

import (
	"context"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
)

func (c Client) ListConnections(ctx context.Context, token string) (contracts.Connections, error) {
	var connections contracts.Connections
	err := c.request(ctx, http.MethodGet, "/api-connections", token, http.StatusOK, &connections)
	return connections, err
}

func (c Client) ListProviders(ctx context.Context, token string) (contracts.Providers, error) {
	var providers contracts.Providers
	err := c.request(ctx, http.MethodGet, "/api-providers", token, http.StatusOK, &providers)
	return providers, err
}
