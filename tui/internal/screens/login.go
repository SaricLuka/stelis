package screens

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

const (
	usernameField = "username"
	passwordField = "password"
)

var loginRetry = components.NewShortcut("Retry", "Enter", "enter")

type loginHealthChecked struct {
	screen *loginScreen
	err    error
}

type loginCompleted struct {
	screen  *loginScreen
	session config.Session
	err     error
}

type loginScreen struct {
	menu   *mainMenu
	keys   *huh.KeyMap
	cancel context.CancelFunc
	form   *components.FittedForm
	retry  bool
	status string
}

func (*loginScreen) commandScreen() command.Screen { return command.Login }

func (s *loginScreen) Init() tea.Cmd {
	s.retry = false
	ctx, cancel := context.WithCancel(s.menu.ctx)
	s.cancel = cancel
	return func() tea.Msg {
		_, err := s.menu.client.CheckHealth(ctx)
		return loginHealthChecked{screen: s, err: err}
	}
}

func credentialInputs() (username, password *huh.Input) {
	username = huh.NewInput().
		Title("Username").
		Key(usernameField).
		Prompt(theme.PromptIndent).
		Validate(components.FieldValidator(validations.Username))
	password = huh.NewInput().
		Title("Password").
		Key(passwordField).
		Prompt(theme.PromptIndent).
		EchoMode(huh.EchoModePassword).
		Validate(components.FieldValidator(validations.Password))
	return username, password
}

func (s *loginScreen) newForm() tea.Cmd {
	username, password := credentialInputs()
	s.keys = huh.NewDefaultKeyMap()
	s.form = components.NewFittedForm(huh.ThemeFunc(s.menu.appearance.CredentialsForm), username, password)
	s.form.WithKeyMap(s.keys)
	return s.form.Init()
}

func (s *loginScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if components.BackEsc.Matches(msg) {
			s.stopRequest()
			return s.menu, nil
		}
		if s.retry && loginRetry.Matches(msg) {
			s.status = ""
			return s, s.Init()
		}
	case loginHealthChecked:
		if msg.screen != s {
			return s, nil
		}
		s.stopRequest()
		if msg.err == nil {
			return s, s.newForm()
		}
		s.status = fmt.Sprintf("Server check failed (%v).", msg.err)
		s.retry = true
		return s, nil
	case loginCompleted:
		if msg.screen != s {
			return s, nil
		}
		s.stopRequest()
		if msg.err == nil {
			chats := newChatsScreen(s.menu, msg.session)
			updated := s.menu.settings
			updated.Session = &msg.session
			if err := s.menu.saveSettings(updated); err != nil {
				chats.sessionStatus = "Signed in. Unable to save the session for next launch."
			}
			return chats, nil
		}
		if errors.Is(msg.err, backend.ErrUnauthorized) {
			s.status = "Wrong username or password."
		} else {
			s.status = fmt.Sprintf("Unable to sign in (%v).", msg.err)
		}
		return s, s.newForm()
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

func (s *loginScreen) stopRequest() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (s *loginScreen) submit() tea.Cmd {
	credentials := contracts.Credentials{
		Username: s.form.GetString(usernameField),
		Password: s.form.GetString(passwordField),
	}
	s.form = nil
	s.status = "Signing in…"
	ctx, cancel := context.WithCancel(s.menu.ctx)
	s.cancel = cancel
	return func() tea.Msg {
		token, err := s.menu.client.Login(ctx, credentials)
		session := config.Session{Username: strings.TrimSpace(credentials.Username), Token: token.SessionToken}
		return loginCompleted{screen: s, session: session, err: err}
	}
}

func (s *loginScreen) View() components.ScreenView {
	view := components.ScreenView{
		Header: string(login),
		Body:   s.status,
		Footer: []components.FooterItem{components.Quit, components.BackEsc},
	}
	switch {
	case s.form != nil:
		view.MinBodyRows = 2
		view.Widget = s.form
		view.Footer = append(view.Footer, components.InputNavigation(s.keys.Input))
	case s.retry:
		view.Footer = append(view.Footer, loginRetry)
	default:
		if view.Body == "" {
			view.Body = "Checking server health…"
		}
	}
	return view
}
