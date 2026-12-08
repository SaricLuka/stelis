package screens

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

type healthResult struct {
	screen *healthScreen
	status string
}

type healthScreen struct {
	menu   *mainMenu
	status string
	cancel context.CancelFunc
}

func (*healthScreen) commandScreen() command.Screen { return command.Health }

func (s *healthScreen) Init() tea.Cmd {
	ctx, cancel := context.WithCancel(s.menu.ctx)
	s.cancel = cancel
	s.status = "Checking server health…"
	return func() tea.Msg {
		version, err := s.menu.client.CheckHealth(ctx)
		if err != nil {
			return healthResult{screen: s, status: fmt.Sprintf("Health check failed (%v).", err)}
		}
		status := "Server is healthy."
		// A server-supplied version can contain terminal escape sequences.
		if version != "" && !strings.ContainsFunc(version, unicode.IsControl) {
			status += " Version " + version + "."
		}
		return healthResult{screen: s, status: status}
	}
}

func (s *healthScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case healthResult:
		if msg.screen == s {
			s.cancel()
			s.status = msg.status
		}
	case tea.KeyPressMsg:
		if components.Back.Matches(msg) {
			s.cancel()
			return s.menu, nil
		}
	}
	return s, nil
}

func (s *healthScreen) View() components.ScreenView {
	return components.ScreenView{
		Footer: []components.FooterItem{components.Quit, components.Back},
		Header: string(health),
		Body:   s.status,
	}
}
