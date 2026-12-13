package chat

import (
	"context"
	"errors"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/SaricLuka/stelis/server/internal/httpinput"
	"github.com/SaricLuka/stelis/server/internal/provider"
	"github.com/danielgtaylor/huma/v2"
)

type ChatsOutput struct{ Body contracts.Chats }
type MessagesOutput struct{ Body contracts.Messages }
type ModelsOutput struct{ Body contracts.AIModels }
type IDInput struct {
	ID int64 `path:"id" minimum:"1"`
}

type ListInput struct {
	Before int64 `query:"before" minimum:"0" doc:"Return chats with IDs below this cursor; zero starts at the newest chat."`
	Limit  int   `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type MessagesInput struct {
	IDInput
	After int64 `query:"after" minimum:"0" doc:"Return messages with IDs above this cursor, oldest first."`
	Limit int   `query:"limit" default:"100" minimum:"1" maximum:"200"`
}

type SendInput struct {
	IDInput
	httpinput.Input[contracts.NewMessage]
}

func principal(ctx context.Context) (models.Principal, error) {
	value, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		return models.Principal{}, huma.Error401Unauthorized("A valid session is required.")
	}
	return value, nil
}

func responseError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, apiconnection.ErrNotFound):
		return huma.Error404NotFound("Chat or connection not found.")
	case errors.Is(err, apiconnection.ErrLoginRequired):
		return huma.Error401Unauthorized("Log in again to load your saved API keys.")
	case errors.Is(err, apiconnection.ErrCredential):
		return huma.Error409Conflict("Saved API key changed or is unreadable. Save it again if needed and log in.")
	case errors.Is(err, ErrConflict):
		return huma.Error409Conflict("Chat changed during generation. Reload its messages before trying again.")
	case errors.Is(err, ErrModelUnavailable):
		return &huma.ErrorModel{
			Type:   contracts.ModelUnavailableProblem,
			Title:  "Model unavailable",
			Status: http.StatusUnprocessableEntity,
			Detail: "The selected model is no longer available for this connection. Choose a model from the current list.",
		}
	case errors.Is(err, provider.ErrUpstream):
		return huma.Error502BadGateway("AI provider request failed. Check the connection, selected model and provider availability.")
	default:
		serror.Log(err)
		return huma.Error500InternalServerError("Unable to manage chats.")
	}
}

func RegisterRoutes(api huma.API, service *Service) {
	huma.Get(api, "/chats", func(ctx context.Context, input *ListInput) (*ChatsOutput, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		chats, err := service.List(ctx, p.UserID, input.Before, input.Limit)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ChatsOutput{}
		output.Body = chats
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List your chats" }, huma.OperationTags("Chats"), httpaccess.User)
	huma.Post(api, "/chats", func(ctx context.Context, input *httpinput.Input[contracts.ChatSettings]) (*ChatsOutput, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		chat, err := service.Create(ctx, p.UserID, input.Body)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ChatsOutput{}
		output.Body = contracts.Chats{chat}
		return output, nil
	}, func(op *huma.Operation) {
		op.Summary = "Create a chat"
		op.DefaultStatus = http.StatusCreated
	}, huma.OperationTags("Chats"), httpaccess.User)
	huma.Delete(api, "/chats/{id}", func(ctx context.Context, input *IDInput) (*struct{}, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		if err := service.Delete(ctx, p.UserID, input.ID); err != nil {
			return nil, responseError(err)
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Delete a chat by ID" }, huma.OperationTags("Chats"), httpaccess.User)
	huma.Get(api, "/chats/{id}/messages", func(ctx context.Context, input *MessagesInput) (*MessagesOutput, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		messages, err := service.Messages(ctx, p.UserID, input.ID, input.After, input.Limit)
		if err != nil {
			return nil, responseError(err)
		}
		output := &MessagesOutput{}
		output.Body = messages
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List messages in a chat by ID" }, huma.OperationTags("Chats"), httpaccess.User)
	huma.Post(api, "/chats/{id}/messages", func(ctx context.Context, input *SendInput) (*MessagesOutput, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		messages, err := service.Send(ctx, p, input.ID, input.Body)
		if err != nil {
			return nil, responseError(err)
		}
		output := &MessagesOutput{}
		output.Body = messages
		return output, nil
	}, func(op *huma.Operation) {
		op.Summary = "Send a message to a chat by ID"
		op.DefaultStatus = http.StatusCreated
	}, huma.OperationTags("Chats"), httpaccess.User)
	huma.Get(api, "/chats/connections/{id}/models", func(ctx context.Context, input *IDInput) (*ModelsOutput, error) {
		p, err := principal(ctx)
		if err != nil {
			return nil, err
		}
		available, err := service.Models(ctx, p, input.ID)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ModelsOutput{}
		output.Body = available
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List available models for an API connection by ID" }, huma.OperationTags("Chats"), httpaccess.User)
}
