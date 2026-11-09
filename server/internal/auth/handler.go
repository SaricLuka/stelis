package auth

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/danielgtaylor/huma/v2"
)

type CredentialsInput struct {
	Body Credentials
}

type LoginOutput struct {
	Body Token
}

func RegisterRoutes(api huma.API, service *Service) {
	huma.Post(api, "/auth/login", func(ctx context.Context, input *CredentialsInput) (*LoginOutput, error) {
		token, err := service.Login(ctx, input.Body)
		if errors.Is(err, ErrInvalidCredentials) {
			return nil, huma.Error401Unauthorized("Wrong username or password.")
		}
		if err != nil {
			serror.Log(err)
			return nil, huma.Error500InternalServerError("Unable to log in.")
		}
		output := &LoginOutput{}
		output.Body = token
		return output, nil
	})
	huma.Post(api, "/auth/register", func(ctx context.Context, input *CredentialsInput) (*struct{}, error) {
		err := service.Register(ctx, input.Body)
		if errors.Is(err, ErrInvalidRegistration) {
			return nil, huma.Error400BadRequest(ErrInvalidRegistration.Error())
		}
		if errors.Is(err, ErrUsernameTaken) {
			return nil, huma.Error409Conflict("Username already taken.")
		}
		if err != nil {
			serror.Log(err)
			return nil, huma.Error500InternalServerError("Unable to register.")
		}
		return nil, nil
	})
}
