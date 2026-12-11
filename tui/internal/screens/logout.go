package screens

import (
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

const logoutField = "logout"

type logoutCompleted struct {
	screen *chatsScreen
	err    error
}

func (s *chatsScreen) askLogout() tea.Cmd {
	confirm := huh.NewConfirm().Key(logoutField)
	s.confirm = components.NewFittedForm(huh.ThemeFunc(s.menu.appearance.Form), confirm)
	return s.confirm.Init()
}

func (s *chatsScreen) updateLogout(msg tea.Msg) (screen, tea.Cmd) {
	if result, ok := msg.(logoutCompleted); ok {
		if result.screen != s {
			return s, nil
		}
		if result.err == nil || errors.Is(result.err, backend.ErrUnauthorized) {
			return s.finishLogout(), nil
		}
		s.confirm = nil
		s.status = fmt.Sprintf("Unable to log out (%v).", result.err)
		return s, nil
	}
	if s.confirm.State == huh.StateCompleted {
		return s, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && components.BackEsc.Matches(key) {
		s.confirm = nil
		return s, nil
	}
	_, cmd := s.confirm.Update(msg)
	if s.confirm.State != huh.StateCompleted {
		return s, cmd
	}
	if !s.confirm.GetBool(logoutField) {
		s.confirm = nil
		return s, nil
	}
	return s, func() tea.Msg {
		err := s.menu.client.Logout(s.menu.ctx, s.session.Token)
		return logoutCompleted{screen: s, err: err}
	}
}

func (s *chatsScreen) finishLogout() screen {
	s.menu.status = ""
	if err := s.forgetSession(); err != nil {
		s.menu.status = "Logged out. Unable to remove the saved session."
	}
	return s.menu
}

func (s *chatsScreen) forgetSession() error {
	if session := s.menu.settings.Session; session != nil && session.Token == s.session.Token {
		// A later settings save must not restore a rejected or revoked token.
		s.menu.settings.Session = nil
		return s.menu.saveSettings(s.menu.settings)
	}
	return nil
}

func (s *chatsScreen) logoutView() components.ScreenView {
	if s.confirm.State == huh.StateCompleted {
		return components.ScreenView{Header: "Log out?", Body: "Logging out…"}
	}
	return components.ScreenView{
		Header: "Log out?",
		Widget: s.confirm,
	}
}
