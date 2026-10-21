package server

import (
	"github.com/SaricLuka/stelis/internal/health"
	"github.com/danielgtaylor/huma/v2"
)

func registerRoutes(api huma.API, version string) {
	health.RegisterRoutes(api, version)
}
