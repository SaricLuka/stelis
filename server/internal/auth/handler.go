package auth

import (
	"context"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/danielgtaylor/huma/v2"
)

type LoginInput struct {
	Body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
}

type LoginOutput struct {
	Body struct {
		SessionToken string `json:"sessionToken"`
	}
}

func RegisterRoutes(api huma.API, service *Service) {
	huma.Post(api, "/auth/login", func(ctx context.Context, input *LoginInput) (*LoginOutput, error) {
		token, err := service.Login(ctx, input.Body.Username, input.Body.Password)
		if err != nil {
			serror.New("Login failed", err).Log()
			return nil, huma.Error401Unauthorized("Wrong Username or Password.")
		}
		output := &LoginOutput{}
		output.Body.SessionToken = token
		return output, nil
	})
}
