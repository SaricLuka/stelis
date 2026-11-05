package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/SaricLuka/stelis/server"
	"github.com/SaricLuka/stelis/tui"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Stelis failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("Starting Stelis", "backend_version", server.Version(), "frontend_version", tui.Version())

	return runBoth(ctx, func(ctx context.Context) error {
		return server.Run(ctx, "server/resources/config/config.yaml")
	}, tui.Run)
}

func runBoth(ctx context.Context, backend, frontend func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, 2)
	go func() { results <- backend(ctx) }()
	go func() { results <- frontend(ctx) }()

	err := <-results
	cancel()
	return errors.Join(err, <-results)
}
