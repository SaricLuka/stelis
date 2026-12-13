package command

import (
	"charm.land/bubbles/v2/key"

	"github.com/SaricLuka/stelis/tui/internal/components"
)

var (
	Open         = components.NewShortcut("Commands", "Ctrl+X", "ctrl+x")
	selectOption = components.NewShortcut("Select", "Enter", "enter")
	openCommand  = components.NewShortcut("Open", "Enter/Tab", "enter", "tab")
	closePrompt  = components.NewShortcut("Close", "Esc", "esc")
	move         = components.NewListMovement(
		key.NewBinding(key.WithKeys("up"), key.WithHelp("↑", "up")),
		key.NewBinding(key.WithKeys("down"), key.WithHelp("↓", "down")),
	)
)
