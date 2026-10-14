package main

import (
	"log/slog"
	"os"

	"github.com/SaricLuka/stelis/internal/config"
	"github.com/SaricLuka/stelis/internal/server"
)

func main() {
	if err := runServer(); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

func runServer() error {
	settings, err := config.Load("resources/config/config.yaml")
	if err != nil {
		return err
	}

	return server.Run(settings.Server)
}
