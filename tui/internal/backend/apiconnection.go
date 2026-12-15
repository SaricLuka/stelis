package backend

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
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

func connectionPath(id int64) string {
	return fmt.Sprintf("/api-connections/%d", id)
}

func (c Client) GetConnection(ctx context.Context, token string, id int64) (models.Connection, error) {
	var result contracts.Connections
	err := c.request(ctx, http.MethodGet, connectionPath(id), token, http.StatusOK, &result)
	return singleConnection(result, id, err)
}

func (c Client) CreateConnection(ctx context.Context, token string, settings contracts.ConnectionSettings) (models.Connection, error) {
	return c.saveConnection(ctx, token, 0, settings)
}

func (c Client) UpdateConnection(ctx context.Context, token string, id int64, settings contracts.ConnectionSettings) (models.Connection, error) {
	if id <= 0 {
		return models.Connection{}, errors.New("invalid connection id")
	}
	return c.saveConnection(ctx, token, id, settings)
}

func (c Client) saveConnection(ctx context.Context, token string, id int64, settings contracts.ConnectionSettings) (models.Connection, error) {
	method, path, status := http.MethodPost, "/api-connections", http.StatusCreated
	if id != 0 {
		method, path, status = http.MethodPut, connectionPath(id), http.StatusOK
	}
	var result contracts.Connections
	err := c.sendJSON(ctx, requestTimeout, method, path, token, settings, status, &result)
	// Session middleware challenges expired bearer tokens. A password
	// rejection from the connection handler has no bearer challenge.
	if failure, ok := errors.AsType[responseStatusError](err); ok && settings.Password != "" && failure.status == http.StatusUnauthorized && !failure.bearerChallenge {
		return models.Connection{}, errors.New("wrong account password")
	}
	return singleConnection(result, id, err)
}

func singleConnection(result contracts.Connections, id int64, err error) (models.Connection, error) {
	if err != nil {
		return models.Connection{}, err
	}
	if len(result) != 1 || result[0].ID <= 0 || (id != 0 && result[0].ID != id) || result[0].ProviderID <= 0 {
		return models.Connection{}, errors.New("the server returned an invalid connection")
	}
	return result[0], nil
}

func (c Client) DeleteConnection(ctx context.Context, token string, id int64) error {
	return c.request(ctx, http.MethodDelete, connectionPath(id), token, http.StatusNoContent, nil)
}

func (c Client) ListProtocols(ctx context.Context, token string) (contracts.Protocols, error) {
	var protocols contracts.Protocols
	err := c.request(ctx, http.MethodGet, "/api-protocols", token, http.StatusOK, &protocols)
	return protocols, err
}
