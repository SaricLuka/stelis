package server

import (
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repositories struct {
	auth        *auth.Repository
	connections *apiconnection.Repository
}

func newRepositories(db *pgxpool.Pool) repositories {
	return repositories{
		auth:        auth.NewRepository(db),
		connections: apiconnection.NewRepository(db),
	}
}
