package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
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

type bootstrapRepository struct {
	authRepository
	lookupErr, createErr error
	lookups, creates     int
	username, hash, role string
}

func (r *bootstrapRepository) GetUserByUsername(_ context.Context, username string) (models.User, error) {
	r.lookups++
	r.username = username
	return models.User{RoleID: 2, PasswordHash: "existing"}, r.lookupErr
}
func (r *bootstrapRepository) CreateUser(_ context.Context, username, hash, role string) error {
	r.creates++
	r.username = username
	r.hash = hash
	r.role = role
	return r.createErr
}
func TestEnsureAdmin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Secret1!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	databaseErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name                          string
		disabled                      bool
		lookupErr, createErr, wantErr error
		lookups, creates              int
	}{
		{name: "disabled", disabled: true},
		{name: "existing account", lookups: 1},
		{name: "create admin", lookupErr: pgx.ErrNoRows, lookups: 1, creates: 1},
		{name: "lookup failure", lookupErr: databaseErr, wantErr: databaseErr, lookups: 1},
		{name: "concurrent creation", lookupErr: pgx.ErrNoRows, createErr: ErrUsernameTaken, lookups: 1, creates: 1},
		{name: "insert failure", lookupErr: pgx.ErrNoRows, createErr: databaseErr, wantErr: databaseErr, lookups: 1, creates: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &bootstrapRepository{lookupErr: tc.lookupErr, createErr: tc.createErr}
			service := &Service{repository: repo}
			credentials := contracts.Credentials{Username: "admin", Password: string(hash)}
			if tc.disabled {
				credentials = contracts.Credentials{}
			}
			if err := service.EnsureAdmin(context.Background(), credentials.Username, credentials.Password); !errors.Is(err, tc.wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.lookups != tc.lookups || repo.creates != tc.creates {
				t.Fatal("incorrect repository calls")
			}
			if repo.creates > 0 {
				if repo.username != credentials.Username || repo.hash != credentials.Password || repo.role != "admin" {
					t.Fatal("incorrect admin role or changed password hash")
				}
			}
		})
	}
}

func TestRegisterUsesUserRole(t *testing.T) {
	repo := &bootstrapRepository{}
	service := &Service{repository: repo}
	credentials := contracts.Credentials{Username: "alice", Password: "Secret1!"}
	if err := service.Register(context.Background(), credentials); err != nil {
		t.Fatal(err)
	}
	if repo.role != "user" || repo.username != credentials.Username {
		t.Fatal("registration must create a standard user")
	}
	if bcrypt.CompareHashAndPassword([]byte(repo.hash), []byte(credentials.Password)) != nil {
		t.Fatal("registration did not hash the password")
	}
}

func TestLogoutDisposesSessionCredentials(t *testing.T) {
	for _, repoErr := range []error{nil, errors.New("database unavailable")} {
		cleaned := int64(0)
		service := &Service{repository: logoutRepository{deleteSession: func(context.Context, int64) error { return repoErr }}}
		service.SetSessionCredentials(sessionCredentialHooks{lock: func(id int64) { cleaned = id }})
		err := service.Logout(context.Background(), 7)
		if !errors.Is(err, repoErr) {
			t.Fatal("unexpected logout error")
		}
		if (cleaned == 7) != (repoErr == nil) {
			t.Fatal("session credentials not disposed after successful logout")
		}
	}
}

type loginRepository struct {
	authRepository
	hash      string
	created   models.Session
	deleted   int64
	createErr error
}

func (r *loginRepository) GetUserByUsername(context.Context, string) (models.User, error) {
	return models.User{ID: 42, PasswordHash: r.hash}, nil
}
func (r *loginRepository) CreateSession(_ context.Context, session models.Session) (models.Session, error) {
	session.ID = 7
	r.created = session
	return session, r.createErr
}
func (r *loginRepository) DeleteSession(_ context.Context, id int64) error {
	r.deleted = id
	return nil
}

func TestLoginUnlocksOnlyAfterPasswordVerification(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Secret1!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, password       string
		createErr, unlockErr error
	}{
		{name: "success", password: "Secret1!"},
		{name: "wrong password", password: "Wrong1!"},
		{name: "session failure", password: "Secret1!", createErr: errors.New("database unavailable")},
		{name: "unlock failure", password: "Secret1!", unlockErr: errors.New("credential lookup unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &loginRepository{hash: string(hash), createErr: tc.createErr}
			s := &Service{repository: repo, sessionLifetime: 24 * time.Hour}
			calls, cleaned := 0, int64(0)
			s.SetSessionCredentials(sessionCredentialHooks{unlock: func(_ context.Context, p models.Principal, password string) error {
				calls++
				if p.SessionID != 7 || p.UserID != 42 || p.ExpiresAt != repo.created.ExpiresAt || password != "Secret1!" {
					t.Fatal("wrong identity or password sent to unlock")
				}
				return tc.unlockErr
			}, lock: func(id int64) { cleaned = id }})
			token, err := s.Login(context.Background(), contracts.Credentials{Username: "alice", Password: tc.password})
			if tc.name == "success" {
				if err != nil || token.SessionToken == "" || calls != 1 {
					t.Fatal("login did not unlock credentials", err)
				}
				expected := sha256.Sum256([]byte(token.SessionToken))
				if !bytes.Equal(repo.created.TokenHash, expected[:]) {
					t.Fatal("session token hash mismatch")
				}
				if lifetime := time.Until(repo.created.ExpiresAt); lifetime < 24*time.Hour-time.Second || lifetime > 24*time.Hour {
					t.Fatal("incorrect login lifetime")
				}
			} else if err == nil || token.SessionToken != "" {
				t.Fatal("failed login returned a session")
			}
			if tc.name == "wrong password" && (!errors.Is(err, ErrInvalidCredentials) || calls != 0 || repo.created.ID != 0) {
				t.Fatal("invalid password created or unlocked session")
			}
			if tc.name == "session failure" && calls != 0 {
				t.Fatal("failed session creation unlocked keys")
			}
			if tc.name == "unlock failure" && (calls != 1 || repo.deleted != 7 || cleaned != 7) {
				t.Fatal("failed unlock left active session or cached credentials")
			}
		})
	}
}

type sessionCredentialHooks struct {
	unlock func(context.Context, models.Principal, string) error
	lock   func(int64)
}

func (h sessionCredentialHooks) UnlockSession(ctx context.Context, p models.Principal, password string) error {
	if h.unlock != nil {
		return h.unlock(ctx, p, password)
	}
	return nil
}
func (h sessionCredentialHooks) LockSession(id int64) {
	if h.lock != nil {
		h.lock(id)
	}
}
