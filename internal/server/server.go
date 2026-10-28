package server

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/SaricLuka/stelis/internal/config"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func Run(settings config.Config, version string) error {
	db, err := newDatabasePool(context.Background(), settings.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	repositories := newRepositories(db)
	services := newServices(repositories, settings)

	address := net.JoinHostPort(settings.Server.Host, strconv.Itoa(settings.Server.Port))
	mux := http.NewServeMux()

	apiConfig := huma.DefaultConfig("Stelis API", version)
	apiConfig.CreateHooks = nil
	api := humago.New(mux, apiConfig)

	registerRoutes(api, version, services.auth)

	baseURL := "http://localhost:" + strconv.Itoa(settings.Server.Port)

	slog.Info("Starting server", "url", baseURL)
	slog.Info("API documentation", "url", baseURL+"/docs")
	return http.ListenAndServe(address, logRequests(mux))
}
