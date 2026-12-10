package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/SaricLuka/stelis/internal/contracts"
)

// ErrUsernameTaken means the requested username is already registered.
var ErrUsernameTaken = errors.New("username already taken")

func (c Client) Login(ctx context.Context, credentials contracts.Credentials) (contracts.Token, error) {
	var token contracts.Token
	if err := c.postCredentials(ctx, "/auth/login", credentials, http.StatusOK, &token); err != nil {
		return contracts.Token{}, err
	}
	if token.SessionToken == "" || strings.ContainsAny(token.SessionToken, " \t\r\n") {
		return contracts.Token{}, errors.New("the server returned an invalid session")
	}
	return token, nil
}

func (c Client) Logout(ctx context.Context, token string) error {
	return c.request(ctx, http.MethodPost, "/auth/logout", token, nil, http.StatusNoContent, nil)
}

func (c Client) Register(ctx context.Context, credentials contracts.Credentials) error {
	err := c.postCredentials(ctx, "/auth/register", credentials, http.StatusNoContent, nil)
	if errors.Is(err, responseStatusError(http.StatusConflict)) {
		return ErrUsernameTaken
	}
	return err
}

func (c Client) postCredentials(ctx context.Context, path string, credentials contracts.Credentials, wantStatus int, output any) error {
	body, err := json.Marshal(credentials)
	if err != nil {
		return errors.New("unable to prepare credentials")
	}
	return c.request(ctx, http.MethodPost, path, "", bytes.NewReader(body), wantStatus, output)
}
