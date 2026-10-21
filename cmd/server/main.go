package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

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

	data, err := os.ReadFile("VERSION")
	if err != nil {
		return fmt.Errorf("read VERSION: %w", err)
	}
	version := strings.TrimSpace(string(data))
	if version == "" {
		return fmt.Errorf("VERSION must not be empty")
	}

	return server.Run(settings.Server, version)
}
