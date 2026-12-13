package command

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func TestPromptDropsCanceledLoad(t *testing.T) {
	var loadErr error
	catalog := Catalog{{
		Name: "pick",
		Open: func(Catalog) Output {
			return Output{
				Heading: "Loading",
				Load: func(ctx context.Context) Output {
					loadErr = ctx.Err()
					return Output{Heading: "Choices"}
				},
			}
		},
	}}

	appearance := new(theme.Appearance)
	old := NewPrompt(t.Context(), catalog, Main, appearance, 80)
	closed, load := old.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if closed || load == nil {
		t.Fatal("selecting the command should start a load")
	}
	old.Close()
	current := NewPrompt(t.Context(), catalog, Main, appearance, 80)
	closed, cmd := current.Update(load())
	if loadErr != context.Canceled || closed || cmd != nil || !current.searching {
		t.Fatal("closing the originating prompt should cancel the load and discard its result")
	}
}
