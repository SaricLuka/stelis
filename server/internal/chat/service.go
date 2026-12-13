// Package chat manages user-owned conversations and saved AI turns.
package chat

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/provider"
)

var (
	ErrNotFound         = errors.New("chat or connection not found")
	ErrConflict         = errors.New("chat changed during generation")
	ErrModelUnavailable = errors.New("model unavailable for the selected connection")
)

type chatRepository interface {
	Create(context.Context, int64, contracts.ChatSettings) (models.Chat, error)
	Get(context.Context, int64, int64) (models.Chat, error)
	List(context.Context, int64, int64, int) (contracts.Chats, error)
	Delete(context.Context, int64, int64) error
	Messages(context.Context, int64, int64, int64, int) (contracts.Messages, error)
	History(context.Context, int64, int64) (contracts.Messages, error)
	SaveTurn(context.Context, models.Chat, string, string) (contracts.Messages, error)
}

type connectionResolver interface {
	Resolve(context.Context, models.Principal, int64) (apiconnection.RuntimeConnection, error)
}

type Service struct {
	repository  chatRepository
	connections connectionResolver
	ai          provider.Protocol
}

func NewService(repository *Repository, connections *apiconnection.Service, ai provider.Protocol) *Service {
	return &Service{repository: repository, connections: connections, ai: ai}
}

func (s *Service) Create(ctx context.Context, userID int64, settings contracts.ChatSettings) (models.Chat, error) {
	return s.repository.Create(ctx, userID, settings)
}

func (s *Service) List(ctx context.Context, userID, before int64, limit int) (contracts.Chats, error) {
	return s.repository.List(ctx, userID, before, limit)
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	return s.repository.Delete(ctx, userID, id)
}

func (s *Service) Messages(ctx context.Context, userID, id, after int64, limit int) (contracts.Messages, error) {
	return s.repository.Messages(ctx, userID, id, after, limit)
}

func (s *Service) Models(ctx context.Context, principal models.Principal, connectionID int64) (contracts.AIModels, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	connection, err := s.connections.Resolve(ctx, principal, connectionID)
	if err != nil {
		return nil, err
	}
	return s.ai.Models(ctx, connection)
}

func (s *Service) Send(ctx context.Context, principal models.Principal, id int64, input contracts.NewMessage) (contracts.Messages, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	chat, err := s.repository.Get(ctx, principal.UserID, id)
	if err != nil {
		return nil, err
	}
	target := contracts.ChatTarget{ConnectionID: chat.ConnectionID, Model: chat.Model}
	if input.Target != nil {
		target = *input.Target
	}
	connection, err := s.connections.Resolve(ctx, principal, target.ConnectionID)
	if err != nil {
		return nil, err
	}
	available, err := s.ai.Models(ctx, connection)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(available, func(model contracts.AIModel) bool {
		return model.ID == target.Model
	}) {
		return nil, ErrModelUnavailable
	}
	// Send the complete saved history to the provider.
	history, err := s.repository.History(ctx, principal.UserID, id)
	if err != nil {
		return nil, err
	}
	history = append(history, models.Message{Role: "user", Content: input.Content})
	reply, err := s.ai.Reply(ctx, connection, target.Model, history)
	if err != nil {
		return nil, err
	}
	return s.repository.SaveTurn(ctx, chat, input.Content, reply)
}
