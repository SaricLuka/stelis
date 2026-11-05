package auth

import (
	"context"
	"time"

	"github.com/SaricLuka/stelis/internal/serror"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository      *Repository
	sessionLifetime time.Duration
}

func NewService(repository *Repository, sessionLifetime time.Duration) *Service {
	return &Service{repository: repository, sessionLifetime: sessionLifetime}
}

func (s *Service) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.validateCredentials(ctx, username, password)
	if err != nil {
		return "", err
	}
	return s.createSession(ctx, user.ID)
}

func (s *Service) validateCredentials(ctx context.Context, username, password string) (User, error) {
	user, err := s.repository.GetUserByUsername(ctx, username)
	if err != nil {
		return User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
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
