package screens

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/components"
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
	screen *loginScreen
	token  contracts.Token
	err    error
}

type loginScreen struct {
	menu   *mainMenu
	keys   *huh.KeyMap
	cancel context.CancelFunc
	form   *huh.Form
	width  int
	retry  bool
	status string
}

func (s *loginScreen) Init() tea.Cmd {
	s.retry = false
	ctx, cancel := context.WithCancel(s.menu.ctx)
	s.cancel = cancel
	return func() tea.Msg {
		_, err := s.menu.client.CheckHealth(ctx)
		return loginHealthChecked{screen: s, err: err}
	}
}

func (s *loginScreen) newForm() tea.Cmd {
	username := huh.NewInput().
		Title("Username").
		Key(usernameField).
		Prompt(theme.PromptIndent).
		Validate(components.FieldValidator(validations.Username))
	password := huh.NewInput().
		Title("Password").
		Key(passwordField).
		Prompt(theme.PromptIndent).
		EchoMode(huh.EchoModePassword).
		Validate(components.FieldValidator(validations.Password))

	s.keys = huh.NewDefaultKeyMap()
	s.form = huh.NewForm(huh.NewGroup(username, password)).
		WithTheme(theme.LoginForm).
		WithKeyMap(s.keys).
		WithShowHelp(false).
		WithWidth(s.width)
	return s.form.Init()
}

func (s *loginScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width = msg.Width
		if s.form != nil {
			s.form.WithWidth(s.width)
		}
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
			return newChatsScreen(s.menu, msg.token.SessionToken), nil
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
		return loginCompleted{screen: s, token: token, err: err}
	}
}

func (s *loginScreen) View() tea.View {
	view := components.ScreenView{
		Header: string(login),
		Body:   s.status,
		Footer: []components.FooterItem{components.Quit, components.BackEsc},
	}
	switch {
	case s.form != nil:
		if view.Body != "" {
			view.Body += "\n\n"
		}
		view.Body += s.form.View()
		view.Footer = append(view.Footer, components.InputNavigation(s.keys.Input))
	case s.retry:
		view.Footer = append(view.Footer, loginRetry)
	default:
		if view.Body == "" {
			view.Body = "Checking server health…"
		}
	}
	return view.Render()
}
