package server

import (
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/SaricLuka/stelis/internal/config"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func Run(settings config.ServerConfig, version string) error {
	address := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	mux := http.NewServeMux()

	apiConfig := huma.DefaultConfig("Stelis API", version)
	apiConfig.CreateHooks = nil
	api := humago.New(mux, apiConfig)

	registerRoutes(api, version)

	baseURL := "http://localhost:" + strconv.Itoa(settings.Port)

	slog.Info("Starting server", "url", baseURL)
	slog.Info("API documentation", "url", baseURL+"/docs")
	return http.ListenAndServe(address, mux)
}
