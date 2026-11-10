package server

import (
	"context"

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

	return httpserver.Run(ctx, settings.Server, Version(), services.auth, services.connections)
}
