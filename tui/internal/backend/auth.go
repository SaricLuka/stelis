package backend

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/SaricLuka/stelis/internal/contracts"
)

// ErrUsernameTaken means the requested username is already registered.
var ErrUsernameTaken = errors.New("username already taken")

func (c Client) Login(ctx context.Context, credentials contracts.Credentials) (contracts.Token, error) {
	var token contracts.Token
	if err := c.postJSON(ctx, requestTimeout, "/auth/login", "", credentials, http.StatusOK, &token); err != nil {
		return contracts.Token{}, err
	}
	if token.SessionToken == "" || strings.ContainsAny(token.SessionToken, " \t\r\n") {
		return contracts.Token{}, errors.New("the server returned an invalid session")
	}
	return token, nil
}

func (c Client) Logout(ctx context.Context, token string) error {
	return c.request(ctx, http.MethodPost, "/auth/logout", token, http.StatusNoContent, nil)
}

func (c Client) Register(ctx context.Context, credentials contracts.Credentials) error {
	err := c.postJSON(ctx, requestTimeout, "/auth/register", "", credentials, http.StatusNoContent, nil)
	if statusErr, ok := errors.AsType[responseStatusError](err); ok && statusErr.status == http.StatusConflict {
		return ErrUsernameTaken
	}
	return err
}

func (c Client) SessionInfo(ctx context.Context, token string) (contracts.SessionInfo, error) {
	var info contracts.SessionInfo
	err := c.request(ctx, http.MethodGet, "/auth/session", token, http.StatusOK, &info)
	return info, err
}
