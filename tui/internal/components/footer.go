package components

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// FooterItem supplies a label for the screen footer.
type FooterItem interface{ String() string }

type footerText string

func (t footerText) String() string { return string(t) }

// Shortcut keeps a key binding and its footer label together.
type Shortcut struct{ binding key.Binding }

func NewShortcut(label, keysLabel string, keys ...string) Shortcut {
	return Shortcut{key.NewBinding(key.WithKeys(keys...), key.WithHelp(keysLabel, label))}
}

func (c Shortcut) String() string {
	help := c.binding.Help()
	return help.Desc + ": " + help.Key
}

func (c Shortcut) Matches(msg tea.KeyPressMsg) bool { return key.Matches(msg, c.binding) }

var (
	Quit    = NewShortcut("Quit", "Ctrl+C", "ctrl+c")
	Back    = NewShortcut("Back", "Esc/←/A", "esc", "left", "a", "A")
	BackEsc = NewShortcut("Back", "Esc", "esc")
	Select  = NewShortcut("Select", "Enter/→/D", "enter", "right", "d", "D")
)

// InputNavigation describes the keys Huh uses to move between text fields and submit.
type InputNavigation huh.InputKeyMap

func (n InputNavigation) String() string {
	return "Next: " + strings.Join(n.Next.Keys(), "/") +
		" · Previous: " + n.Prev.Help().Key +
		" · Submit: " + n.Submit.Help().Key
}

// shortcutLabels keeps each shortcut together when it fits on a row.
func shortcutLabels(items []FooterItem, width int) string {
	const separator = " │ "
	var rows []string
	var row string
	for _, item := range items {
		label := item.String()
		switch {
		case row == "":
			row = label
		case lipgloss.Width(row+separator+label) <= width:
			row += separator + label
		default:
			rows = append(rows, lipgloss.Wrap(row, width, ""))
			row = label
		}
	}
	if row != "" {
		rows = append(rows, lipgloss.Wrap(row, width, ""))
	}
	return strings.Join(rows, "\n")
}
