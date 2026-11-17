package server

import (
	"context"
	"fmt"
	"time"

	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/SaricLuka/stelis/server/internal/httpserver"
)

// Run loads the backend configuration and starts the HTTP server.
func Run(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}

	db, err := newDatabasePool(ctx, settings.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	repositories := newRepositories(db)
	services := newServices(repositories, settings)
	defer services.connections.Close()

	// Bound startup database work before opening the HTTP listener.
	startupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	err = services.auth.EnsureAdmin(startupCtx, settings.Admin.Username, settings.Admin.PasswordHash)
	cancel()
	if err != nil {
		return fmt.Errorf("initialize admin account: %w", err)
	}

	return httpserver.Run(ctx, settings.Server, Version(), services.auth, services.connections, repositories.admin, services.chats)
}
