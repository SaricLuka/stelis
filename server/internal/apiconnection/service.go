// Package apiconnection manages user-owned AI API connection settings.
package apiconnection

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
)

var (
	ErrNotFound         = errors.New("connection not found")
	ErrProviderNotFound = errors.New("provider not found")
	ErrPasswordRequired = errors.New("account password required to encrypt API key")
)

type connectionRepository interface {
	List(context.Context, int64) ([]models.Connection, error)
	Get(context.Context, int64, int64) (models.Connection, error)
	Create(context.Context, models.Connection) (models.Connection, error)
	Update(context.Context, models.Connection, bool) (models.Connection, error)
	Delete(context.Context, int64, int64) error
	ListProviders(context.Context) ([]models.Provider, error)
	ListProtocols(context.Context) ([]models.Protocol, error)
	Credential(context.Context, int64, int64) (RuntimeConnection, error)
}

type Service struct {
	repository  connectionRepository
	passwords   passwordVerifier
	credentials credentialCache
}

type passwordVerifier interface {
	VerifyPassword(context.Context, int64, string) error
}

func NewService(repository *Repository, passwords passwordVerifier) *Service {
	return &Service{repository: repository, passwords: passwords}
}

func (s *Service) List(ctx context.Context, userID int64) ([]models.Connection, error) {
	return s.repository.List(ctx, userID)
}

func (s *Service) Get(ctx context.Context, userID, id int64) (models.Connection, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) Create(ctx context.Context, principal models.Principal, settings contracts.ConnectionSettings) (models.Connection, error) {
	connection, err := s.prepareConnection(ctx, principal.UserID, settings)
	if err != nil {
		return models.Connection{}, err
	}
	saved, err := s.repository.Create(ctx, connection)
	if err == nil && connection.TokenEncrypted != nil {
		s.setSessionKey(principal, saved.ID, *settings.Token, connection.TokenEncrypted)
	}
	return saved, err
}

func (s *Service) Update(ctx context.Context, principal models.Principal, id int64, settings contracts.ConnectionSettings) (models.Connection, error) {
	connection, err := s.prepareConnection(ctx, principal.UserID, settings)
	if err != nil {
		return models.Connection{}, err
	}
	connection.ID = id
	saved, err := s.repository.Update(ctx, connection, settings.Token != nil)
	if err == nil && (settings.Token != nil || !saved.HasToken) {
		token := ""
		if settings.Token != nil {
			token = *settings.Token
		}
		s.setSessionKey(principal, saved.ID, token, connection.TokenEncrypted)
	}
	return saved, err
}

func (s *Service) prepareConnection(ctx context.Context, userID int64, settings contracts.ConnectionSettings) (models.Connection, error) {
	connection := models.Connection{UserID: userID, ProviderID: settings.ProviderID, Name: settings.Name}
	if settings.Token == nil || *settings.Token == "" {
		return connection, nil
	}
	if settings.Password == "" {
		return models.Connection{}, ErrPasswordRequired
	}
	if err := s.passwords.VerifyPassword(ctx, userID, settings.Password); err != nil {
		return models.Connection{}, err
	}
	encrypted, err := encryptToken(*settings.Token, settings.Password)
	if err != nil {
		return models.Connection{}, err
	}
	connection.TokenEncrypted = &encrypted
	return connection, nil
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	return s.repository.Delete(ctx, userID, id)
}

func (s *Service) ListProviders(ctx context.Context) ([]models.Provider, error) {
	return s.repository.ListProviders(ctx)
}

func (s *Service) ListProtocols(ctx context.Context) ([]models.Protocol, error) {
	return s.repository.ListProtocols(ctx)
}
