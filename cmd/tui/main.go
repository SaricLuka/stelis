package main

import (
	"context"
	"fmt"
	"os"

	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/SaricLuka/stelis/tui"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(tui.Version())
		return
	}

	logging.Bootstrap(os.Stderr)
	if err := tui.Run(context.Background()); err != nil {
		serror.New("TUI failed", err).Log()
		os.Exit(1)
	}
}
