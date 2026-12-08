package screens

import (
	"context"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

const (
	login    components.MenuItem = "Login"
	health   components.MenuItem = "Check health"
	settings components.MenuItem = "Settings"
)

type mainMenu struct {
	ctx        context.Context
	client     backend.Client
	items      components.MenuList
	appearance *theme.Appearance
}

func newMainMenu(ctx context.Context, appearance *theme.Appearance) *mainMenu {
	items := []list.Item{login, health, settings}
	return &mainMenu{
		ctx:        ctx,
		client:     backend.NewClient(backend.DefaultURL),
		items:      components.NewMenuList(items, appearance, components.ListMove),
		appearance: appearance,
	}
}

func (*mainMenu) commandScreen() command.Screen { return command.Main }

func (*mainMenu) Init() tea.Cmd { return nil }

func (m *mainMenu) Update(msg tea.Msg) (screen, tea.Cmd) {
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
	return m, m.items.Update(msg)
}

func (m *mainMenu) View() components.ScreenView {
	return components.ScreenView{
		Header:      "Welcome to Stelis!",
		Footer:      []components.FooterItem{components.Quit, components.Select, components.ListMove},
		MinBodyRows: len(m.items.Items()),
		Widget:      &m.items,
	}
}
