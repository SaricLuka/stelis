package server

import (
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repositories struct {
	auth *auth.Repository
}

func newRepositories(db *pgxpool.Pool) repositories {
	return repositories{
		auth: auth.NewRepository(db),
	}
}
