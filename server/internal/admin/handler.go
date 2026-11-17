package admin

import (
	"context"
	"errors"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/SaricLuka/stelis/server/internal/httpinput"
	"github.com/danielgtaylor/huma/v2"
)

type repository interface {
	ListUsers(context.Context) (contracts.Users, error)
	ListSessions(context.Context, int64) (contracts.Sessions, error)
	DeleteUser(context.Context, int64) error
	ChangeRole(context.Context, int64, int64) error
	DeleteSession(context.Context, int64) error
	ListRoles(context.Context) (contracts.Roles, error)
	CreateProvider(context.Context, contracts.ProviderSettings) (models.Provider, error)
}

type IDInput struct {
	ID int64 `path:"id" minimum:"1"`
}
type RoleInput struct {
	IDInput
	httpinput.Input[contracts.UserRole]
}
type UsersOutput struct{ Body contracts.Users }
type SessionsOutput struct{ Body contracts.Sessions }
type RolesOutput struct{ Body contracts.Roles }
type ProvidersOutput struct{ Body contracts.Providers }

func responseError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound("User or session not found.")
	case errors.Is(err, ErrRoleNotFound):
		return huma.Error422UnprocessableEntity("Role not found.", &huma.ErrorDetail{Location: "body.roleId", Message: "Role not found."})
	case errors.Is(err, ErrProtocolNotFound):
		return huma.Error422UnprocessableEntity("Protocol not found.", &huma.ErrorDetail{Location: "body.protocolId", Message: "Protocol not found."})
	case errors.Is(err, ErrProviderExists):
		return huma.Error409Conflict("Provider name already exists.", &huma.ErrorDetail{Location: "body.name", Message: "Provider name already exists."})
	default:
		serror.Log(err)
		return huma.Error500InternalServerError("Unable to complete administrator operation.")
	}
}

// RegisterRoutes uses the shared session middleware to enforce admin access.
func RegisterRoutes(api huma.API, repo repository) {
	huma.Get(api, "/admin/users", func(ctx context.Context, _ *struct{}) (*UsersOutput, error) {
		users, err := repo.ListUsers(ctx)
		if err != nil {
			return nil, responseError(err)
		}
		output := &UsersOutput{}
		output.Body = users
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List users" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Get(api, "/admin/users/{id}/sessions", func(ctx context.Context, input *IDInput) (*SessionsOutput, error) {
		sessions, err := repo.ListSessions(ctx, input.ID)
		if err != nil {
			return nil, responseError(err)
		}
		output := &SessionsOutput{}
		output.Body = sessions
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List sessions by user ID" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Delete(api, "/admin/users/{id}", func(ctx context.Context, input *IDInput) (*struct{}, error) {
		if err := repo.DeleteUser(ctx, input.ID); err != nil {
			return nil, responseError(err)
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Delete a user by ID" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Put(api, "/admin/users/{id}/role", func(ctx context.Context, input *RoleInput) (*struct{}, error) {
		if err := repo.ChangeRole(ctx, input.ID, input.Body.RoleID); err != nil {
			return nil, responseError(err)
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Change user role by ID" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Delete(api, "/admin/sessions/{id}", func(ctx context.Context, input *IDInput) (*struct{}, error) {
		if err := repo.DeleteSession(ctx, input.ID); err != nil {
			return nil, responseError(err)
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Revoke a session by ID" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Get(api, "/admin/roles", func(ctx context.Context, _ *struct{}) (*RolesOutput, error) {
		roles, err := repo.ListRoles(ctx)
		if err != nil {
			return nil, responseError(err)
		}
		output := &RolesOutput{}
		output.Body = roles
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "List roles" }, huma.OperationTags("Admin"), httpaccess.Admin)
	huma.Post(api, "/api-providers", func(ctx context.Context, input *httpinput.Input[contracts.ProviderSettings]) (*ProvidersOutput, error) {
		provider, err := repo.CreateProvider(ctx, input.Body)
		if err != nil {
			return nil, responseError(err)
		}
		output := &ProvidersOutput{}
		output.Body = contracts.Providers{provider}
		return output, nil
	}, func(op *huma.Operation) {
		op.DefaultStatus = http.StatusCreated
		op.Summary = "Add API provider"
	}, huma.OperationTags("Admin"), httpaccess.Admin)
}
