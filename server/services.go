package server

import (
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/config"
)

type services struct {
	auth        *auth.Service
	connections *apiconnection.Service
}

func newServices(repos repositories, settings config.Config) services {
	authService := auth.NewService(repos.auth, settings.Auth.SessionLifetime)
	connections := apiconnection.NewService(repos.connections, authService)
	authService.SetSessionCredentials(connections)
	return services{
		auth:        authService,
		connections: connections,
	}
}
