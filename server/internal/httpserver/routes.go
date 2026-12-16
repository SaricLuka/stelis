package httpserver

import (
	"github.com/SaricLuka/stelis/server/internal/admin"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/chat"
	"github.com/SaricLuka/stelis/server/internal/health"
	"github.com/danielgtaylor/huma/v2"
)

func registerRoutes(api huma.API, version string, authService *auth.Service, connectionService *apiconnection.Service, adminRepository *admin.Repository, chatService *chat.Service) {
	configureSessionAuth(api, authService)
	health.RegisterRoutes(api, version)
	registerBrowser(api)
	chat.RegisterRoutes(api, chatService)
	auth.RegisterRoutes(api, authService)
	apiconnection.RegisterRoutes(api, connectionService)
	admin.RegisterRoutes(api, adminRepository)
}
