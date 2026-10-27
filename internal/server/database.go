package server

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/SaricLuka/stelis/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newDatabasePool(ctx context.Context, settings config.DatabaseConfig) (*pgxpool.Pool, error) {
	databaseURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(settings.User, settings.Password),
		Host:   net.JoinHostPort(settings.Host, strconv.Itoa(settings.Port)),
		Path:   "/" + settings.Name,
	}
	query := databaseURL.Query()
	query.Set("sslmode", settings.SSLMode)
	databaseURL.RawQuery = query.Encode()

	db, err := pgxpool.New(ctx, databaseURL.String())
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	return db, nil
}
