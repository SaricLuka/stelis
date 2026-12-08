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

func (c Client) Login(ctx context.Context, credentials contracts.Credentials) (contracts.Token, error) {
	body, err := json.Marshal(credentials)
	if err != nil {
		return contracts.Token{}, errors.New("unable to prepare credentials")
	}

	var token contracts.Token
	if err := c.request(ctx, http.MethodPost, "/auth/login", "", bytes.NewReader(body), http.StatusOK, &token); err != nil {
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
