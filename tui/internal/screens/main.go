package screens

import (
	"context"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

const (
	login    components.MenuItem = "Login"
	health   components.MenuItem = "Check health"
	settings components.MenuItem = "Settings"
	register components.MenuItem = "Register"
)

type mainMenu struct {
	ctx        context.Context
	client     backend.Client
	items      components.MenuList
	appearance *theme.Appearance
	status     string
	settings   config.Config
	save       func(config.Config) error
}

func (m *mainMenu) saveSettings(settings config.Config) error {
	if err := m.save(settings); err != nil {
		return err
	}
	m.settings = settings
	return nil
}

func newMainMenu(ctx context.Context, appearance *theme.Appearance, preferences config.Config, save func(config.Config) error) *mainMenu {
	items := []list.Item{login, health, settings, register}
	return &mainMenu{
		ctx:        ctx,
		client:     backend.NewClient(backend.DefaultURL()),
		items:      components.NewMenuList(items, appearance, components.ListMove),
		appearance: appearance,
		settings:   preferences,
		save:       save,
	}
}

func (*mainMenu) commandScreen() command.Screen { return command.Main }

func (*mainMenu) Init() tea.Cmd { return nil }

func (m *mainMenu) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && components.Select.Matches(key) {
		m.status = ""
		switch m.items.SelectedItem() {
		case login:
			return &loginScreen{menu: m}, nil
		case health:
			return &healthScreen{menu: m}, nil
		case settings:
			return &settingsScreen{menu: m}, nil
		case register:
			return &registerScreen{menu: m}, nil
		}
	}
	return m, m.items.Update(msg)
}

func (m *mainMenu) View() components.ScreenView {
	return components.ScreenView{
		Header:      "Welcome to Stelis!",
		Body:        m.status,
		Footer:      []components.FooterItem{components.Quit, components.Select, components.ListMove},
		MinBodyRows: len(m.items.Items()),
		Widget:      &m.items,
	}
}
