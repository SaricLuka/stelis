package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/SaricLuka/stelis/server/internal/admin"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/chat"
	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

func newAPI(mux *http.ServeMux, version string) huma.API {
	apiConfig := huma.DefaultConfig("Stelis API", version)
	apiConfig.CreateHooks = nil
	return humago.New(mux, apiConfig)
}

// OpenAPI builds the same route descriptions without starting a listener.
// Registration never calls handlers, so no database or services are needed.
func OpenAPI(version string) *huma.OpenAPI {
	api := newAPI(http.NewServeMux(), version)
	registerRoutes(api, version, nil, nil, nil, nil)
	return api.OpenAPI()
}

func Run(ctx context.Context, settings config.ServerConfig, version string, authService *auth.Service, connectionService *apiconnection.Service, adminRepository *admin.Repository, chatService *chat.Service) error {
	address := net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port))
	mux := http.NewServeMux()

	api := newAPI(mux, version)
	registerRoutes(api, version, authService, connectionService, adminRepository, chatService)

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: logRequests(recoverPanics(trimParams(mux)))}
	stopped := make(chan struct{})
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				slog.Error("HTTP shutdown failed", "error", err)
				_ = srv.Close()
			}
		case <-stopped:
		}
	}()

	baseURL := "http://localhost:" + strconv.Itoa(settings.Port)

	slog.Info("Starting server", "url.full", baseURL)
	slog.Info("API documentation", "url.full", baseURL+"/docs")
	err = srv.Serve(listener)
	close(stopped)
	<-shutdownDone
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
