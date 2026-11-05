package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/SaricLuka/stelis/server"
)

func main() {
	if err := runServer(); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

func runServer() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.Run(ctx, "server/resources/config/config.yaml")
}
