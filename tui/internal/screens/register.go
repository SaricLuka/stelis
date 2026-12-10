package screens

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type registerCompleted struct {
	screen *registerScreen
	err    error
}

type registerScreen struct {
	menu     *mainMenu
	keys     *huh.KeyMap
	form     *components.FittedForm
	cancel   context.CancelFunc
	username string
	status   string
}

func (*registerScreen) commandScreen() command.Screen { return command.Register }

func (s *registerScreen) Init() tea.Cmd {
	username, password := credentialInputs()
	var enteredPassword string
	username.Value(&s.username)
	password.Value(&enteredPassword)
	confirmation := huh.NewInput().
		Title("Confirm password").
		Prompt(theme.PromptIndent).
		EchoMode(huh.EchoModePassword).
		Validate(func(value string) error {
			if value != enteredPassword {
				return errors.New("Passwords must match.")
			}
			return nil
		})

	s.keys = huh.NewDefaultKeyMap()
	s.form = components.NewFittedForm(huh.ThemeFunc(s.menu.appearance.CredentialsForm), username, password, confirmation)
	s.form.WithKeyMap(s.keys)
	return s.form.Init()
}

func (s *registerScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if components.BackEsc.Matches(msg) {
			if s.cancel != nil {
				s.cancel()
			}
			return s.menu, nil
		}
	case registerCompleted:
		if msg.screen != s || s.cancel == nil {
			return s, nil
		}
		s.cancel = nil
		switch {
		case msg.err == nil:
			s.menu.items.ResetSelected()
			s.menu.status = "Account created. Select Login to sign in."
			return s.menu, nil
		case errors.Is(msg.err, backend.ErrUsernameTaken):
			s.status = "Username already taken."
		default:
			s.status = fmt.Sprintf("Unable to register (%v).", msg.err)
		}
		return s, s.Init()
	}
	if s.form == nil {
		return s, nil
	}
	_, cmd := s.form.Update(msg)
	if s.form.State == huh.StateCompleted {
		return s, s.submit()
	}
	return s, cmd
}

func (s *registerScreen) submit() tea.Cmd {
	credentials := contracts.Credentials{
		Username: s.username,
		Password: s.form.GetString(passwordField),
	}
	s.form = nil
	ctx, cancel := context.WithCancel(s.menu.ctx)
	s.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		err := s.menu.client.Register(ctx, credentials)
		return registerCompleted{screen: s, err: err}
	}
}

func (s *registerScreen) View() components.ScreenView {
	view := components.ScreenView{
		Header: string(register),
		Body:   s.status,
		Footer: []components.FooterItem{components.Quit, components.BackEsc},
	}
	if s.form != nil {
		view.MinBodyRows = 3
		view.Widget = s.form
		view.Footer = append(view.Footer, components.InputNavigation(s.keys.Input))
	} else {
		view.Body = "Creating account…"
	}
	return view
}
