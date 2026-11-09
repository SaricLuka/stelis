package httpserver

import (
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/health"
	"github.com/danielgtaylor/huma/v2"
)

func registerRoutes(api huma.API, version string, authService *auth.Service) {
	configureSessionAuth(api, authService)
	health.RegisterRoutes(api, version)
	auth.RegisterRoutes(api, authService)
}
