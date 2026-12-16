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

// NewSession creates an embedded TUI without accessing the native config file.
// The host can persist preferences as JSON. Login tokens stay in the session.
func NewSession(ctx context.Context, preferences string, save func(string) error, options ...tea.ProgramOption) *tea.Program {
	settings := config.LoadPreferences(preferences)
	savePreferences := func(updated config.Config) error {
		data, err := updated.Preferences()
		if err != nil {
			return err
		}
		return save(data)
	}
	model := screens.New(ctx, settings, savePreferences)
	return tea.NewProgram(model, append(options, tea.WithContext(ctx))...)
}
