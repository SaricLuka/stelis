package apiconnection

import (
	"context"
	"errors"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/SaricLuka/stelis/server/internal/httpinput"
	"github.com/danielgtaylor/huma/v2"
)

type ConnectionsOutput struct {
	Body contracts.Connections
}

type ProtocolsOutput struct{ Body contracts.Protocols }

type ProvidersOutput struct {
	Body contracts.Providers
}

type ConnectionInput struct {
	ID int64 `path:"id" minimum:"1"`
}

type UpdateInput struct {
	ConnectionInput
	httpinput.Input[contracts.ConnectionSettings]
}

func currentPrincipal(ctx context.Context) (models.Principal, error) {
	principal, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		return models.Principal{}, huma.Error401Unauthorized("A valid session is required.")
	}
	return principal, nil
}

func responseError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound("Connection not found.")
	case errors.Is(err, ErrProviderNotFound):
		return huma.Error422UnprocessableEntity("Provider not found.", &huma.ErrorDetail{Location: "body.providerId", Message: "Provider not found."})
	case errors.Is(err, ErrPasswordRequired):
		return huma.Error422UnprocessableEntity("Account password required.", &huma.ErrorDetail{Location: "body.password", Message: "Your account password is required when supplying an API key."})
	case errors.Is(err, auth.ErrInvalidCredentials):
		return huma.Error401Unauthorized("Wrong account password.")
	default:
		serror.Log(err)
		return huma.Error500InternalServerError("Unable to manage API connections.")
	}
}

func RegisterRoutes(api huma.API, service *Service) {
	huma.Get(api, "/api-protocols", func(ctx context.Context, _ *struct{}) (*ProtocolsOutput, error) {
		if _, err := currentPrincipal(ctx); err != nil {
			return nil, err
		}
		protocols, err := service.ListProtocols(ctx)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ProtocolsOutput{}
		output.Body = protocols
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List available AI API protocols" }, huma.OperationTags("API Protocols"), httpaccess.User)

	huma.Get(api, "/api-providers", func(ctx context.Context, _ *struct{}) (*ProvidersOutput, error) {
		if _, err := currentPrincipal(ctx); err != nil {
			return nil, err
		}
		providers, err := service.ListProviders(ctx)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ProvidersOutput{}
		output.Body = providers
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List API providers" }, huma.OperationTags("API Providers"), httpaccess.User)
	huma.Get(api, "/api-connections", func(ctx context.Context, _ *struct{}) (*ConnectionsOutput, error) {
		principal, err := currentPrincipal(ctx)
		if err != nil {
			return nil, err
		}
		connections, err := service.List(ctx, principal.UserID)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ConnectionsOutput{}
		output.Body = connections
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List your API connections" }, huma.OperationTags("API Connections"), httpaccess.User)
	huma.Get(api, "/api-connections/{id}", func(ctx context.Context, input *ConnectionInput) (*ConnectionsOutput, error) {
		principal, err := currentPrincipal(ctx)
		if err != nil {
			return nil, err
		}
		connection, err := service.Get(ctx, principal.UserID, input.ID)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ConnectionsOutput{}
		output.Body = contracts.Connections{connection}
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "Get an API connection by ID" }, huma.OperationTags("API Connections"), httpaccess.User)
	huma.Post(api, "/api-connections", func(ctx context.Context, input *httpinput.Input[contracts.ConnectionSettings]) (*ConnectionsOutput, error) {
		principal, err := currentPrincipal(ctx)
		if err != nil {
			return nil, err
		}
		connection, err := service.Create(ctx, principal, input.Body)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ConnectionsOutput{}
		output.Body = contracts.Connections{connection}
		return output, nil
	}, func(operation *huma.Operation) {
		operation.Summary = "Create an API connection"
		operation.DefaultStatus = http.StatusCreated
	}, huma.OperationTags("API Connections"), httpaccess.User)
	huma.Put(api, "/api-connections/{id}", func(ctx context.Context, input *UpdateInput) (*ConnectionsOutput, error) {
		principal, err := currentPrincipal(ctx)
		if err != nil {
			return nil, err
		}
		connection, err := service.Update(ctx, principal, input.ID, input.Body)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ConnectionsOutput{}
		output.Body = contracts.Connections{connection}
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "Update an API connection by ID" }, huma.OperationTags("API Connections"), httpaccess.User)
	huma.Delete(api, "/api-connections/{id}", func(ctx context.Context, input *ConnectionInput) (*struct{}, error) {
		principal, err := currentPrincipal(ctx)
		if err != nil {
			return nil, err
		}
		if err := service.Delete(ctx, principal.UserID, input.ID); err != nil {
			return nil, responseError(err)
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Delete an API connection by ID" }, huma.OperationTags("API Connections"), httpaccess.User)
}
