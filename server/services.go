package server

import (
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/config"
)

type services struct {
	auth *auth.Service
}

func newServices(repos repositories, settings config.Config) services {
	return services{
		auth: auth.NewService(repos.auth, settings.Auth.SessionLifetime),
	}
}
