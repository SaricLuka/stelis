package server

import (
	"github.com/SaricLuka/stelis/server/internal/admin"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/chat"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repositories struct {
	chats       *chat.Repository
	admin       *admin.Repository
	auth        *auth.Repository
	connections *apiconnection.Repository
}

func newRepositories(db *pgxpool.Pool) repositories {
	return repositories{
		chats:       chat.NewRepository(db),
		admin:       admin.NewRepository(db),
		auth:        auth.NewRepository(db),
		connections: apiconnection.NewRepository(db),
	}
}
