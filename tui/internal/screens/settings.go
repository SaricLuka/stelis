package screens

import (
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

type settingsScreen struct{ menu *mainMenu }

func (*settingsScreen) commandScreen() command.Screen { return command.Settings }

func (*settingsScreen) Init() tea.Cmd { return nil }

func (s *settingsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && components.Back.Matches(key) {
		return s.menu, nil
	}
	return s, nil
}

func (*settingsScreen) View() components.ScreenView {
	return components.ScreenView{
		Footer: []components.FooterItem{components.Quit, components.Back},
		Header: string(settings),
		Body:   "Backend: " + backend.DefaultURL(),
	}
}
