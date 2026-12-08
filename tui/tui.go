package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/screens"
)

// Run starts the terminal UI and waits for it to exit or for ctx to be canceled.
func Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // Stop outstanding screen requests when Bubble Tea exits.

	_, err := tea.NewProgram(screens.New(ctx), tea.WithContext(ctx)).Run()
	if ctxErr := ctx.Err(); ctxErr != nil && errors.Is(err, ctxErr) {
		return nil
	}
	return err
}
