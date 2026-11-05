package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"

	"github.com/SaricLuka/stelis/server/internal/config"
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
			LogLevel: tracelog.LogLevelInfo,
			Config:   &tracelog.TraceLogConfig{TimeKey: "duration"},
			Logger: tracelog.LoggerFunc(func(ctx context.Context, level tracelog.LogLevel, msg string, data map[string]any) {
				logLevel := slog.LevelInfo
				if level == tracelog.LogLevelError {
					logLevel = slog.LevelError
				} else if level == tracelog.LogLevelWarn {
					logLevel = slog.LevelWarn
				}
				slog.Log(ctx, logLevel, "PostgreSQL "+msg, "details", data)
			}),
		}
	}

	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	return db, nil
}
