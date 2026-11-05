package tui

import (
	"context"
	"log/slog"
)

// Run keeps the TUI placeholder alive until cancellation.
// Terminal screens will be implemented here in a future change.
func Run(ctx context.Context) error {
	slog.Info("TUI is not implemented yet", "version", Version())
	<-ctx.Done()
	return nil
}
