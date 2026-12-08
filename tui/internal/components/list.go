package components

import (
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// MenuItem is a text-only choice in a menu list.
type MenuItem string

func (item MenuItem) FilterValue() string { return string(item) }

type listMovement struct {
	up, down key.Binding
}

// ListMove lists the movement keys used by NewMenuList.
var ListMove = listMovement{
	up:   key.NewBinding(key.WithKeys("up", "w", "W"), key.WithHelp("↑/W", "up")),
	down: key.NewBinding(key.WithKeys("down", "s", "S"), key.WithHelp("↓/S", "down")),
}

func (m listMovement) String() string {
	return "Move: " + m.up.Help().Key + " or " + m.down.Help().Key
}

// NewMenuList creates a compact list with the shared menu navigation and row style.
func NewMenuList(items []list.Item, height int) list.Model {
	menu := list.New(items, menuDelegate{}, 0, height)
	menu.SetShowTitle(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.SetFilteringEnabled(false)
	menu.InfiniteScrolling = true
	menu.KeyMap = list.KeyMap{CursorUp: ListMove.up, CursorDown: ListMove.down}
	return menu
}

type menuDelegate struct{}

func (menuDelegate) Height() int                         { return 1 }
func (menuDelegate) Spacing() int                        { return 0 }
func (menuDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (menuDelegate) Render(w io.Writer, menu list.Model, index int, item list.Item) {
	// Bubbles requires FilterValue even with filtering off. Each item supplies its display label there.
	label := item.FilterValue()
	row := theme.PromptIndent + label
	if index == menu.Index() {
		row = theme.Primary.Render(theme.FlowerPrompt + label)
	}
	_, _ = io.WriteString(w, row)
}
