package server

import (
	"github.com/SaricLuka/stelis/internal/auth"
	"github.com/SaricLuka/stelis/internal/health"
	"github.com/danielgtaylor/huma/v2"
)

func registerRoutes(api huma.API, version string, authService *auth.Service) {
	health.RegisterRoutes(api, version)
	auth.RegisterRoutes(api, authService)
}
