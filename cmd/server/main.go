package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/SaricLuka/stelis/internal/envfile"
	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/server"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(server.Version())
		return
	}

	// Bootstrap logging is available even if environment or logger setup fails.
	logging.Bootstrap(os.Stdout)
	if err := envfile.Load(".env"); err != nil {
		serror.New("Load environment", err).Log()
		os.Exit(1)
	}
	if err := logging.Configure(os.Stdout); err != nil {
		serror.New("Configure logging", err).Log()
		os.Exit(1)
	}
	if err := runServer(); err != nil {
		serror.New("Server failed", err).Log()
		os.Exit(1)
	}
}

func runServer() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return server.Run(ctx)
}
