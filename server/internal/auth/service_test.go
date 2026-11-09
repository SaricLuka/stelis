package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRegisterRejectsInvalidCredentials(t *testing.T) {
	service := NewService(nil, 0)
	for _, test := range []struct {
		name        string
		credentials Credentials
	}{
		{"empty username", Credentials{Password: "password"}},
		{"short username", Credentials{Username: "ab", Password: "password"}},
		{"spaces around short username", Credentials{Username: " ab ", Password: "password"}},
		{"long username", Credentials{Username: strings.Repeat("a", 33), Password: "password"}},
		{"empty password", Credentials{Username: "alice"}},
		{"long password", Credentials{Username: "alice", Password: strings.Repeat("a", 73)}},
		{"multibyte password over byte limit", Credentials{Username: "alice", Password: strings.Repeat("é", 37)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := service.Register(context.Background(), test.credentials); !errors.Is(err, ErrInvalidRegistration) {
				t.Fatalf("expected invalid registration, got %v", err)
			}
		})
	}
}
