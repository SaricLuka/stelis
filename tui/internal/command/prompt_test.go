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

func TestEscapeIgnoresOldLoadWhenReopeningCommand(t *testing.T) {
	catalog := Catalog{{Name: "pick", Open: func(Catalog) Output {
		return Output{Heading: "Loading", Load: func(context.Context) Output { return Output{Heading: "Choices"} }}
	}}}
	prompt := NewPrompt(t.Context(), catalog, Main, new(theme.Appearance), 80)
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	_, load := prompt.Update(enter)
	late := load()
	if closed, _ := prompt.Update(tea.KeyPressMsg{Code: tea.KeyEsc}); closed || !prompt.searching {
		t.Fatal("Esc during loading should return to commands")
	}
	_, reload := prompt.Update(enter)
	if closed, _ := prompt.Update(late); closed || prompt.output.Heading != "Loading" {
		t.Fatal("a canceled result replaced the new load")
	}
	if closed, _ := prompt.Update(reload()); closed || prompt.output.Heading != "Choices" {
		t.Fatal("the current load should still complete")
	}
}

func TestCommandsLoadOnlyIntoOriginatingPrompt(t *testing.T) {
	newPrompt := func() *Prompt {
		return NewPrompt(t.Context(), Catalog{{Name: "help"}}, Chats, new(theme.Appearance), 80)
	}
	old := newPrompt()
	reply := &catalogResult{commands: Catalog{{Name: "admin"}}}
	old.Close()
	current := newPrompt()
	defer current.Close()
	current.Update(Message{prompt: old, catalog: reply})
	if len(current.adminCommands) != 0 {
		t.Fatal("a late response changed the reopened picker")
	}
	current.Update(Message{prompt: current, catalog: reply})
	if len(current.adminCommands) != 1 || len(current.options.Items()) != 1 || current.options.SelectedItem().FilterValue() != "/help" {
		t.Fatal("loading extra commands should preserve selection")
	}
}
