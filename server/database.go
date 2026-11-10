package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"

	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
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

	poolConfig, err := pgxpool.ParseConfig(databaseURL.String())
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	if settings.LogQueries {
		poolConfig.ConnConfig.Tracer = &tracelog.TraceLog{
			LogLevel: tracelog.LogLevelDebug,
			Config:   &tracelog.TraceLogConfig{TimeKey: "duration"},
			Logger: tracelog.LoggerFunc(func(ctx context.Context, _ tracelog.LogLevel, msg string, data map[string]any) {
				// Query arguments and full database errors can contain encrypted
				// credentials, password hashes, or rejected row contents.
				details := make(map[string]any)
				for _, key := range []string{"sql", "commandTag", "duration", "pid"} {
					if value, ok := data[key]; ok {
						details[key] = value
					}
				}
				if err, ok := data["err"].(error); ok {
					details["failed"] = true
					var databaseError *pgconn.PgError
					if errors.As(err, &databaseError) {
						details["sqlState"] = databaseError.Code
					}
				}
				slog.Log(ctx, slog.LevelDebug, "PostgreSQL "+msg, "details", details)
			}),
		}
	}

	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	return db, nil
}
