package screens

import (
	"context"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

const (
	login    components.MenuItem = "Login"
	health   components.MenuItem = "Check health"
	settings components.MenuItem = "Settings"
)

type mainMenu struct {
	ctx    context.Context
	client backend.Client
	items  list.Model
}

func newMainMenu(ctx context.Context) *mainMenu {
	items := []list.Item{login, health, settings}
	return &mainMenu{
		ctx:    ctx,
		client: backend.NewClient(backend.DefaultURL),
		items:  components.NewMenuList(items, len(items)),
	}
}

func (*mainMenu) Init() tea.Cmd { return nil }

func (m *mainMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && components.Select.Matches(key) {
		switch m.items.SelectedItem() {
		case login:
			return &loginScreen{menu: m}, nil
		case health:
			return &healthScreen{menu: m}, nil
		case settings:
			return &settingsScreen{menu: m}, nil
		}
	}
	var cmd tea.Cmd
	m.items, cmd = m.items.Update(msg)
	return m, cmd
}

func (m *mainMenu) View() tea.View {
	return (components.ScreenView{
		Header: "Welcome to Stelis!",
		Body:   m.items.View(),
		Footer: []components.FooterItem{components.Quit, components.Select, components.ListMove},
	}).Render()
}
