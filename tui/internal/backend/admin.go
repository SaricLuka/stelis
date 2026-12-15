package backend

import (
	"context"
	"fmt"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
)

func (c Client) ListUsers(ctx context.Context, token string) (contracts.Users, error) {
	var users contracts.Users
	err := c.request(ctx, http.MethodGet, "/admin/users", token, http.StatusOK, &users)
	return users, err
}

func (c Client) ListRoles(ctx context.Context, token string) (contracts.Roles, error) {
	var roles contracts.Roles
	err := c.request(ctx, http.MethodGet, "/admin/roles", token, http.StatusOK, &roles)
	return roles, err
}

func (c Client) ListSessions(ctx context.Context, token string, userID int64) (contracts.Sessions, error) {
	var sessions contracts.Sessions
	path := fmt.Sprintf("/admin/users/%d/sessions", userID)
	err := c.request(ctx, http.MethodGet, path, token, http.StatusOK, &sessions)
	return sessions, err
}

func (c Client) ChangeRole(ctx context.Context, token string, userID int64, role contracts.UserRole) error {
	path := fmt.Sprintf("/admin/users/%d/role", userID)
	return c.sendJSON(ctx, requestTimeout, http.MethodPut, path, token, role, http.StatusNoContent, nil)
}

func (c Client) DeleteUser(ctx context.Context, token string, id int64) error {
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("/admin/users/%d", id), token, http.StatusNoContent, nil)
}

func (c Client) RevokeSession(ctx context.Context, token string, id int64) error {
	return c.request(ctx, http.MethodDelete, fmt.Sprintf("/admin/sessions/%d", id), token, http.StatusNoContent, nil)
}

func (c Client) CreateProvider(ctx context.Context, token string, settings contracts.ProviderSettings) error {
	return c.postJSON(ctx, requestTimeout, "/api-providers", token, settings, http.StatusCreated, nil)
}
