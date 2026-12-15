package auth

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server/internal/httpaccess"
	"github.com/SaricLuka/stelis/server/internal/httpinput"
	"github.com/danielgtaylor/huma/v2"
)

type LoginOutput struct {
	Body struct{ contracts.Token }
}

type SessionOutput struct {
	Body struct{ contracts.SessionInfo }
}

func RegisterRoutes(api huma.API, service *Service) {
	huma.Get(api, "/auth/session", func(ctx context.Context, _ *struct{}) (*SessionOutput, error) {
		principal, ok := PrincipalFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("A valid session is required.")
		}
		output := &SessionOutput{}
		output.Body.SessionInfo = contracts.SessionInfo{
			UserID: principal.UserID, SessionID: principal.SessionID, Role: principal.Role,
		}
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "Get the current session and role" }, huma.OperationTags("Auth"), httpaccess.User)

	huma.Post(api, "/auth/logout", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		principal, ok := PrincipalFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("A valid session is required.")
		}
		if err := service.Logout(ctx, principal.SessionID); err != nil {
			serror.Log(err)
			return nil, huma.Error500InternalServerError("Unable to log out.")
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Log out of the current session" }, huma.OperationTags("Auth"), httpaccess.User)
	huma.Post(api, "/auth/login", func(ctx context.Context, input *httpinput.Input[contracts.Credentials]) (*LoginOutput, error) {
		token, err := service.Login(ctx, input.Body)
		if errors.Is(err, ErrInvalidCredentials) {
			return nil, huma.Error401Unauthorized("Wrong username or password.")
		}
		if err != nil {
			serror.Log(err)
			return nil, huma.Error500InternalServerError("Unable to log in.")
		}
		output := &LoginOutput{}
		output.Body.Token = token
		return output, nil
	}, func(op *huma.Operation) { op.Summary = "Log in" }, huma.OperationTags("Auth"), httpaccess.Public)
	huma.Post(api, "/auth/register", func(ctx context.Context, input *httpinput.Input[contracts.Credentials]) (*struct{}, error) {
		err := service.Register(ctx, input.Body)
		if errors.Is(err, ErrUsernameTaken) {
			return nil, huma.Error409Conflict("Username already taken.", &huma.ErrorDetail{
				Location: "body.username", Message: "Username already taken.",
			})
		}
		if err != nil {
			serror.Log(err)
			return nil, huma.Error500InternalServerError("Unable to register.")
		}
		return nil, nil
	}, func(op *huma.Operation) { op.Summary = "Register an account" }, huma.OperationTags("Auth"), httpaccess.Public)
}
