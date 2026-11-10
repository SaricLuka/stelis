package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/models"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type sessionRepository struct {
	authRepository
	lookup func(context.Context, []byte) (models.Principal, error)
}

func (r sessionRepository) GetSessionPrincipal(ctx context.Context, hash []byte) (models.Principal, error) {
	return r.lookup(ctx, hash)
}

func TestAuthenticate(t *testing.T) {
	databaseErr := errors.New("database unavailable")
	for _, test := range []struct {
		name      string
		principal models.Principal
		lookupErr error
		wantErr   error
	}{
		{name: "active", principal: models.Principal{SessionID: 42, UserID: 7, Role: "admin", ExpiresAt: time.Now().Add(time.Hour)}},
		{name: "expired", principal: models.Principal{ExpiresAt: time.Now().Add(-time.Second)}, wantErr: ErrInvalidSession},
		{name: "unknown or revoked", lookupErr: fmt.Errorf("lookup: %w", pgx.ErrNoRows), wantErr: ErrInvalidSession},
		{name: "database failure", lookupErr: databaseErr, wantErr: databaseErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			repository := sessionRepository{lookup: func(gotCtx context.Context, hash []byte) (models.Principal, error) {
				if gotCtx != ctx {
					t.Error("context not propagated")
				}
				want := sha256.Sum256([]byte("session-token"))
				if !bytes.Equal(hash, want[:]) {
					t.Error("lookup must use token's SHA-256 hash")
				}
				return test.principal, test.lookupErr
			}}
			service := &Service{repository: repository}
			got, err := service.Authenticate(ctx, "session-token")
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected %v, got %v", test.wantErr, err)
			}
			if err == nil && got != test.principal {
				t.Errorf("expected %+v, got %+v", test.principal, got)
			}
			if err != nil && got != (models.Principal{}) {
				t.Error("failed authentication returned an identity")
			}
		})
	}
}

type passwordRepository struct {
	authRepository
	hash   string
	err    error
	userID int64
}

func (r *passwordRepository) GetPasswordHash(_ context.Context, userID int64) (string, error) {
	r.userID = userID
	return r.hash, r.err
}

func TestVerifyPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Secret1!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	databaseErr := errors.New("database unavailable")
	for _, test := range []struct {
		name, password, hash   string
		repositoryErr, wantErr error
	}{
		{name: "correct", password: "Secret1!", hash: string(hash)},
		{name: "wrong", password: "Wrong1!", hash: string(hash), wantErr: ErrInvalidCredentials},
		{name: "unknown user", repositoryErr: pgx.ErrNoRows, wantErr: ErrInvalidCredentials},
		{name: "database failure", repositoryErr: databaseErr, wantErr: databaseErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := &passwordRepository{hash: test.hash, err: test.repositoryErr}
			service := &Service{repository: repository}
			if err := service.VerifyPassword(context.Background(), 42, test.password); !errors.Is(err, test.wantErr) {
				t.Fatalf("got %v, want %v", err, test.wantErr)
			}
			if repository.userID != 42 {
				t.Fatal("verified a different user's password")
			}
		})
	}
}
