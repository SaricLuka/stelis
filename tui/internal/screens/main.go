package screens

import (
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type mainMenu struct {
	items list.Model
}

func newMainMenu() mainMenu {
	items := []list.Item{login, health, settings}
	menu := list.New(items, menuDelegate{}, 0, len(items))
	menu.SetShowTitle(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.InfiniteScrolling = true
	menu.KeyMap = list.KeyMap{
		CursorUp:   key.NewBinding(key.WithKeys("up", "w", "W")),
		CursorDown: key.NewBinding(key.WithKeys("down", "s", "S")),
	}
	return mainMenu{items: menu}
}

func (s screen) FilterValue() string { return string(s) }

func (m *mainMenu) update(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	switch msg.String() {
	case "enter", "right", "d", "D":
		selected, _ := m.items.SelectedItem().(screen)
		return selected, nil
	}
	var cmd tea.Cmd
	m.items, cmd = m.items.Update(msg)
	return mainScreen, cmd
}

func (m *mainMenu) view() screenView {
	return screenView{
		header:       "Welcome to Stelis!",
		body:         m.items.View(),
		footerExtras: []string{"Select: Enter/→/D", "Move: ↑/↓ or W/S"},
	}
}

type menuDelegate struct{}

func (menuDelegate) Height() int                         { return 1 }
func (menuDelegate) Spacing() int                        { return 0 }
func (menuDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (menuDelegate) Render(w io.Writer, menu list.Model, index int, item list.Item) {
	label := item.FilterValue()
	row := "   " + label
	if index == menu.Index() {
		row = theme.Accent.Render("🌸 " + label)
	}
	_, _ = io.WriteString(w, row)
}
