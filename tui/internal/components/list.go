package components

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// MenuItem is a text-only choice in a menu list.
type MenuItem string

func (item MenuItem) FilterValue() string { return string(item) }

// ListMovement configures the same bindings for navigation and shortcut labels.
type ListMovement struct {
	up, down key.Binding
}

var ListMove = NewListMovement(
	key.NewBinding(key.WithKeys("up", "w", "W"), key.WithHelp("↑/W", "up")),
	key.NewBinding(key.WithKeys("down", "s", "S"), key.WithHelp("↓/S", "down")),
)

func NewListMovement(up, down key.Binding) ListMovement {
	return ListMovement{up: up, down: down}
}

func (m ListMovement) String() string {
	return "Move: " + m.up.Help().Key + " or " + m.down.Help().Key
}

func (m ListMovement) Matches(msg tea.KeyPressMsg) bool {
	return key.Matches(msg, m.up, m.down)
}

// MenuList is a Bubbles list with shared menu navigation and row styling.
type MenuList struct{ list.Model }

func NewMenuList(items []list.Item, appearance *theme.Appearance, movement ListMovement) MenuList {
	menu := list.New(items, menuDelegate{appearance}, 1, 1)
	menu.SetShowTitle(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.SetFilteringEnabled(false)
	menu.InfiniteScrolling = true
	menu.KeyMap = list.KeyMap{CursorUp: movement.up, CursorDown: movement.down}
	return MenuList{menu}
}

func (menu *MenuList) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	menu.Model, cmd = menu.Model.Update(msg)
	return cmd
}

func (menu *MenuList) Resize(width, height int) tea.Cmd {
	if menu.Width() != width || menu.Height() != height {
		menu.SetSize(width, height)
	}
	return nil
}

func (menu *MenuList) withPosition(footer []FooterItem) []FooterItem {
	total := len(menu.VisibleItems())
	position := min(menu.Index()+1, total)
	return append([]FooterItem{footerText(fmt.Sprintf("%d/%d", position, total))}, footer...)
}

type menuDelegate struct{ appearance *theme.Appearance }

func (menuDelegate) Height() int                         { return 1 }
func (menuDelegate) Spacing() int                        { return 0 }
func (menuDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (d menuDelegate) Render(w io.Writer, menu list.Model, index int, item list.Item) {
	// Bubbles requires FilterValue even with filtering off. Each item supplies its display label there.
	label := item.FilterValue()
	row := theme.PromptIndent + label
	if index == menu.Index() {
		row = d.appearance.Selection().Render(theme.FlowerPrompt + label)
	}
	_, _ = io.WriteString(w, row)
}
