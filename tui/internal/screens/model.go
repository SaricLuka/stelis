package screens

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

type screen string

const (
	mainScreen screen = ""
	login      screen = "Login"
	health     screen = "Check health"
	settings   screen = "Settings"
)

type model struct {
	ctx      context.Context
	active   screen
	main     mainMenu
	login    loginScreen
	health   healthScreen
	settings settingsScreen
}

// New returns the terminal model with the main screen open.
func New(ctx context.Context) tea.Model {
	return model{ctx: ctx, main: newMainMenu()}
}

func (model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case healthResult:
		m.health.update(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "left", "a", "A":
			m.active = mainScreen
		default:
			if m.active == mainScreen {
				selected, cmd := m.main.update(msg)
				m.active = selected
				if selected == health {
					cmd = m.health.start(m.ctx)
				}
				return m, cmd
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	switch m.active {
	case login:
		return m.login.view().render()
	case health:
		return m.health.view().render()
	case settings:
		return m.settings.view().render()
	default:
		return m.main.view().render()
	}
}
