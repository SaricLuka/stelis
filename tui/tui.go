package tui

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/screens"
)

// Run starts the terminal UI and waits for it to exit or for ctx to be canceled.
func Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // Stop outstanding screen requests when Bubble Tea exits.

	file, err := config.UserFile()
	if err != nil {
		return fmt.Errorf("locate TUI config: %w", err)
	}
	settings, err := file.LoadOrCreate()
	if err != nil {
		return fmt.Errorf("load TUI config: %w", err)
	}

	_, err = tea.NewProgram(screens.New(ctx, settings, file.Save), tea.WithContext(ctx)).Run()
	if ctxErr := ctx.Err(); ctxErr != nil && errors.Is(err, ctxErr) {
		return nil
	}
	return err
}
