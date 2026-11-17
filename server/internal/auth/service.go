package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUsernameTaken = errors.New("username already taken")
var ErrInvalidSession = errors.New("invalid or expired session")

type Service struct {
	repository      authRepository
	sessionLifetime time.Duration
	credentials     sessionCredentials
}

type sessionCredentials interface {
	UnlockSession(context.Context, models.Principal, string) error
	LockSession(int64)
}

type authRepository interface {
	GetUserByUsername(context.Context, string) (models.User, error)
	GetPasswordHash(context.Context, int64) (string, error)
	CreateUser(context.Context, string, string, string) error
	CreateSession(context.Context, models.Session) (models.Session, error)
	GetSessionPrincipal(context.Context, []byte) (models.Principal, error)
	DeleteSession(context.Context, int64) error
}

func NewService(repository *Repository, sessionLifetime time.Duration) *Service {
	return &Service{repository: repository, sessionLifetime: sessionLifetime}
}

func (s *Service) Login(ctx context.Context, credentials contracts.Credentials) (contracts.Token, error) {
	user, err := s.validateCredentials(ctx, credentials)
	if err != nil {
		return contracts.Token{}, err
	}
	session := models.Session{UserID: user.ID, ExpiresAt: time.Now().Add(s.sessionLifetime)}
	sessionToken, tokenHash := generateToken()
	session.TokenHash = tokenHash
	session, err = s.repository.CreateSession(ctx, session)
	if err != nil {
		return contracts.Token{}, err
	}
	if s.credentials != nil {
		principal := models.Principal{UserID: user.ID, SessionID: session.ID, ExpiresAt: session.ExpiresAt}
		if err := s.credentials.UnlockSession(ctx, principal, credentials.Password); err != nil {
			s.credentials.LockSession(session.ID)
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			cleanupErr := s.repository.DeleteSession(cleanupCtx, session.ID)
			cancel()
			if cleanupErr != nil {
				serror.Log(cleanupErr)
			}
			return contracts.Token{}, err
		}
	}
	return contracts.Token{SessionToken: sessionToken}, nil
}

func (s *Service) Register(ctx context.Context, credentials contracts.Credentials) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(credentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return serror.New("hash password", err)
	}

	return s.repository.CreateUser(ctx, credentials.Username, string(passwordHash), "user")
}

func (s *Service) Logout(ctx context.Context, sessionID int64) error {
	if err := s.repository.DeleteSession(ctx, sessionID); err != nil {
		return err
	}
	if s.credentials != nil {
		s.credentials.LockSession(sessionID)
	}
	return nil
}

func (s *Service) Authenticate(ctx context.Context, sessionToken string) (models.Principal, error) {
	hash := sha256.Sum256([]byte(sessionToken))
	principal, err := s.repository.GetSessionPrincipal(ctx, hash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Principal{}, ErrInvalidSession
	}
	if err != nil {
		return models.Principal{}, err
	}
	if !principal.ExpiresAt.After(time.Now()) {
		return models.Principal{}, ErrInvalidSession
	}
	return principal, nil
}

func (s *Service) validateCredentials(ctx context.Context, credentials contracts.Credentials) (models.User, error) {
	user, err := s.repository.GetUserByUsername(ctx, credentials.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(credentials.Password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return models.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, serror.New("verify password", err)
	}
	return user, nil
}

// VerifyPassword confirms the authenticated user's password before encrypting a key.
func (s *Service) VerifyPassword(ctx context.Context, userID int64, password string) error {
	hash, err := s.repository.GetPasswordHash(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) || errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return serror.New("verify account password", err)
	}
	return nil
}

// EnsureAdmin creates the configured admin only when its username is absent.
// Existing accounts retain their password and role, including non-admin accounts.
func (s *Service) EnsureAdmin(ctx context.Context, username, passwordHash string) error {
	if username == "" && passwordHash == "" {
		return nil
	}
	_, err := s.repository.GetUserByUsername(ctx, username)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	err = s.repository.CreateUser(ctx, username, passwordHash, "admin")
	// Another startup or registration may have created the username meanwhile.
	if errors.Is(err, ErrUsernameTaken) {
		return nil
	}
	return err
}

// SetSessionCredentials wires login/logout key handling during startup.
func (s *Service) SetSessionCredentials(credentials sessionCredentials) { s.credentials = credentials }
