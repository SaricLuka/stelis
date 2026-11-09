package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUsernameTaken = errors.New("username already taken")
var ErrInvalidSession = errors.New("invalid or expired session")

type Credentials struct {
	Username string `json:"username" validate:"username" doc:"Unique username containing 3 to 32 ASCII letters, numbers, underscores, or hyphens."`
	Password string `json:"password" validate:"password" doc:"Required password containing a lowercase letter (a-z), uppercase letter (A-Z), digit (0-9), and special character (punctuation or symbol). At most 72 bytes; surrounding spaces are trimmed and spaces do not count as special characters."`
}

type Token struct {
	SessionToken string `json:"sessionToken"`
}

type Service struct {
	repository      authRepository
	sessionLifetime time.Duration
}

type authRepository interface {
	GetUserByUsername(context.Context, string) (User, error)
	CreateUser(context.Context, string, string) error
	CreateSession(context.Context, Session) error
	GetSessionPrincipal(context.Context, []byte) (Principal, error)
	DeleteSession(context.Context, int64) error
}

func NewService(repository *Repository, sessionLifetime time.Duration) *Service {
	return &Service{repository: repository, sessionLifetime: sessionLifetime}
}

func (s *Service) Login(ctx context.Context, credentials Credentials) (Token, error) {
	user, err := s.validateCredentials(ctx, credentials)
	if err != nil {
		return Token{}, err
	}
	sessionToken, err := s.createSession(ctx, user.ID)
	if err != nil {
		return Token{}, err
	}
	return Token{SessionToken: sessionToken}, nil
}

func (s *Service) Register(ctx context.Context, credentials Credentials) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(credentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return serror.New("hash password", err)
	}

	return s.repository.CreateUser(ctx, credentials.Username, string(passwordHash))
}

func (s *Service) Logout(ctx context.Context, sessionID int64) error {
	return s.repository.DeleteSession(ctx, sessionID)
}

func (s *Service) Authenticate(ctx context.Context, sessionToken string) (Principal, error) {
	hash := sha256.Sum256([]byte(sessionToken))
	principal, err := s.repository.GetSessionPrincipal(ctx, hash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrInvalidSession
	}
	if err != nil {
		return Principal{}, err
	}
	if !principal.ExpiresAt.After(time.Now()) {
		return Principal{}, ErrInvalidSession
	}
	return principal, nil
}

func (s *Service) validateCredentials(ctx context.Context, credentials Credentials) (User, error) {
	user, err := s.repository.GetUserByUsername(ctx, credentials.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(credentials.Password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, serror.New("verify password", err)
	}
	return user, nil
}

func (s *Service) createSession(ctx context.Context, userID int64) (sessionToken string, err error) {
	session := Session{
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.sessionLifetime),
	}
	sessionToken, session.TokenHash = generateToken()

	err = s.repository.CreateSession(ctx, session)
	if err != nil {
		return "", err
	}
	return sessionToken, nil
}
