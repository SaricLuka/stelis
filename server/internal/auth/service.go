package auth

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidRegistration = errors.New("username must contain 3 to 32 characters excluding surrounding spaces, and password must contain 1 to 72 bytes")
var ErrUsernameTaken = errors.New("username already taken")

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Token struct {
	SessionToken string `json:"sessionToken"`
}

type Service struct {
	repository      *Repository
	sessionLifetime time.Duration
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
	usernameLength := utf8.RuneCountInString(strings.Trim(credentials.Username, " "))
	if usernameLength < 3 || usernameLength > 32 || len(credentials.Password) == 0 || len(credentials.Password) > 72 {
		return ErrInvalidRegistration
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(credentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return serror.New("hash password", err)
	}

	return s.repository.CreateUser(ctx, credentials.Username, string(passwordHash))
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
