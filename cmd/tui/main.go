package main

import (
	"context"
	"os"

	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/tui"
)

func main() {
	logging.Bootstrap(os.Stderr)
	if err := tui.Run(context.Background()); err != nil {
		serror.New("TUI failed", err).Log()
		os.Exit(1)
	}
}
