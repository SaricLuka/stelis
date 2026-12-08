package command_test

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/command/builtin"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func newPrompt(commands command.Catalog) *command.Prompt {
	prompt := command.NewPrompt(commands, command.Main, new(theme.Appearance), 30)
	prompt.Focus()
	return prompt
}

func press(prompt *command.Prompt, code rune) bool {
	closed, _ := prompt.HandleKey(tea.KeyPressMsg{Code: code})
	return closed
}

func typeText(prompt *command.Prompt, text string) {
	for _, r := range text {
		prompt.HandleKey(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func TestCommandArrowSelection(t *testing.T) {
	prompt := newPrompt(builtin.Catalog(func(config.Theme) error { return nil }))
	press(prompt, tea.KeyUp)
	if prompt.Panel().Options.SelectedItem().FilterValue() != "/theme" {
		t.Fatal("Up should wrap to the last match and keep it visible")
	}
	press(prompt, tea.KeyDown)
	if prompt.Panel().Options.SelectedItem().FilterValue() != "/help" {
		t.Fatal("Down should wrap to the first match")
	}
	press(prompt, tea.KeyDown)
	press(prompt, tea.KeyTab)
	if got := prompt.Value(); got != "theme " {
		t.Fatalf("Tab completed %q instead of the selected command", got)
	}
	press(prompt, tea.KeyDown)
	if prompt.Panel().Options.SelectedItem().FilterValue() != "stelis" {
		t.Fatal("Down should highlight the second parameter suggestion")
	}
	typeText(prompt, "s")
	if prompt.Panel().Options.SelectedItem().FilterValue() != "stelis" {
		t.Fatal("editing the prefix should reset the highlighted suggestion")
	}
	press(prompt, tea.KeyTab)
	if got := prompt.Value(); got != "theme stelis" {
		t.Fatalf("Tab completed %q instead of the selected argument", got)
	}
}

func TestCommandSuggestionsFollowCursor(t *testing.T) {
	prompt := newPrompt(command.Catalog{{
		Name: "pick",
		Choices: func(previous []string, _ command.Catalog) []string {
			switch {
			case len(previous) == 0:
				return []string{"fruit", "vegetable"}
			case len(previous) == 1 && previous[0] == "fruit":
				return []string{"apple", "banana"}
			case len(previous) == 1 && previous[0] == "vegetable":
				return []string{"carrot", "pea"}
			default:
				return nil
			}
		},
	}})

	check := func(want ...string) {
		t.Helper()
		var got []string
		if options := prompt.Panel().Options; options != nil {
			for _, item := range options.Items() {
				got = append(got, item.FilterValue())
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("suggestions were %q, want %q", got, want)
		}
	}
	typeText(prompt, "pick ")
	check("fruit", "vegetable")
	typeText(prompt, "fruit ")
	check("apple", "banana")
	typeText(prompt, " ")
	check("apple", "banana")
	typeText(prompt, "b")
	check("banana")
	press(prompt, tea.KeyTab)
	if got := prompt.Value(); got != "pick fruit  banana" {
		t.Fatalf("second argument completed to %q", got)
	}
	typeText(prompt, " ")
	check()

	// Moving to an earlier word should use its prefix and preserve the later word.
	prompt.HandleKey(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	prompt.UpdateInput(tea.PasteMsg{Content: "pick frr  banana "})
	press(prompt, tea.KeyHome)
	for range len("pick f") {
		press(prompt, tea.KeyRight)
	}
	check("fruit")
	press(prompt, tea.KeyTab)
	if got := prompt.Value(); got != "pick fruit  banana " {
		t.Fatalf("completing an earlier argument changed the command to %q", got)
	}

	press(prompt, tea.KeyEnd)
	prompt.HandleKey(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	prompt.UpdateInput(tea.PasteMsg{Content: "pick vegetable "})
	check("carrot", "pea")
}

func TestCommandErrors(t *testing.T) {
	for _, test := range []struct {
		input, want string
	}{
		{"/", "Enter a command"},
		{"/bogus", "Unknown command"},
		{"/help bogus", "Unknown help topic"},
		{"/help theme another", "Usage: /help [command]"},
		{"/theme", "Usage: /theme"},
		{"/theme bogus", "Usage: /theme"},
		{"/theme stelis extra", "Usage: /theme"},
	} {
		t.Run(test.input, func(t *testing.T) {
			var saved bool
			prompt := newPrompt(builtin.Catalog(func(config.Theme) error {
				saved = true
				return nil
			}))
			typeText(prompt, strings.TrimPrefix(test.input, "/"))
			closed := press(prompt, tea.KeyEnter)
			output := prompt.Panel()
			if closed || output.Heading != "Command error" ||
				!strings.Contains(strings.Join(output.Lines, " "), test.want) || saved {
				t.Fatalf("expected %q and an unchanged theme", test.want)
			}
			press(prompt, tea.KeyBackspace)
			if len(test.input) > 1 && prompt.Panel().Heading == "Command error" {
				t.Fatal("editing should dismiss the error")
			}
		})
	}
}
