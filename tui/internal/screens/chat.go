package screens

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

var (
	chatPageUp   = components.NewShortcut("Older messages", "PgUp", "pgup")
	chatPageDown = components.NewShortcut("Newer messages", "PgDn", "pgdown")
	chatRetry    = components.NewShortcut("Retry", "Enter", "enter")
	chatSend     = components.NewShortcut("Send", "Enter", "enter")
)

type chatHistoryLoaded struct {
	screen   *chatScreen
	messages contracts.Messages
	err      error
}

type chatMessageSent struct {
	screen   *chatScreen
	messages contracts.Messages
	err      error
}

type chatState uint8

const (
	chatUnopened chatState = iota
	chatLoading
	chatLoadFailed
	chatComposing
	chatSending
)

type chatScreen struct {
	chats         *chatsScreen
	chat          models.Chat
	content       chatContent
	cancelHistory context.CancelFunc
	messages      contracts.Messages
	status        string
	draft         string
	state         chatState
}

func newChatScreen(chats *chatsScreen, chat models.Chat) *chatScreen {
	transcript := viewport.New(viewport.WithWidth(1), viewport.WithHeight(1))
	transcript.SoftWrap = true
	return &chatScreen{chats: chats, chat: chat, content: chatContent{transcript: transcript}}
}

func (*chatScreen) commandScreen() command.Screen { return command.Chat }

func (s *chatScreen) commands() command.Catalog {
	return chatChoiceCommands(s, s.chats, s.chat.ID, s.target(), s.busy)
}

func (s *chatScreen) busy() bool {
	return s.state == chatLoading || s.state == chatSending
}

func (s *chatScreen) originalTarget() contracts.ChatTarget {
	return contracts.ChatTarget{ConnectionID: s.chat.ConnectionID, Model: s.chat.Model}
}

func (s *chatScreen) target() contracts.ChatTarget {
	if target, ok := s.chats.preferences().Chats[s.chat.ID]; ok {
		return target
	}
	return s.originalTarget()
}

func (s *chatScreen) Init() tea.Cmd {
	if s.state != chatUnopened {
		return nil
	}
	return s.loadHistory()
}

func (s *chatScreen) loadHistory() tea.Cmd {
	s.state = chatLoading
	s.status = "Loading conversation…"
	ctx, cancel := context.WithCancel(s.chats.menu.ctx)
	s.cancelHistory = cancel
	return func() tea.Msg {
		messages, err := s.chats.menu.client.ListMessages(ctx, s.chats.session.Token, s.chat.ID)
		return chatHistoryLoaded{screen: s, messages: messages, err: err}
	}
}

func (s *chatScreen) newComposer() tea.Cmd {
	s.state = chatComposing
	input := huh.NewInput().
		Key("message").
		Prompt(theme.PromptIndent).
		Placeholder("Type a message").
		Value(&s.draft).
		Validate(components.FieldValidator(validations.ChatMessage))
	s.content.form = components.NewFittedForm(huh.ThemeFunc(s.chats.menu.appearance.CredentialsForm), input)
	return s.content.form.Init()
}

func (s *chatScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case chatHistoryLoaded:
		if msg.screen != s || s.state != chatLoading {
			return s, nil
		}
		s.cancelHistory()
		s.cancelHistory = nil
		if errors.Is(msg.err, backend.ErrUnauthorized) {
			return s.chats.expiredSession(msg.err), nil
		}
		if msg.err != nil {
			s.state = chatLoadFailed
			s.status = fmt.Sprintf("Unable to load conversation (%v).", msg.err)
			return s, nil
		}
		s.messages = msg.messages
		s.status = ""
		s.updateTranscript()
		return s, s.newComposer()
	case chatMessageSent:
		if msg.screen != s || s.state != chatSending {
			return s, nil
		}
		if errors.Is(msg.err, backend.ErrUnauthorized) {
			return s.chats.expiredSession(msg.err), nil
		}
		switch {
		case errors.Is(msg.err, backend.ErrModelUnavailable):
			s.status = "The selected model is no longer available. Press Ctrl+X and open /model to choose another."
		case msg.err != nil:
			s.status = msg.err.Error()
		default:
			s.status, s.draft = "", ""
			s.messages = append(s.messages, msg.messages...)
		}
		cmd := s.newComposer()
		s.updateTranscript()
		return s, cmd
	case chatChoicesUnauthorized:
		if msg.origin == s {
			return s.chats.expiredSession(msg.err), nil
		}
		return s, nil
	case tea.KeyPressMsg:
		switch {
		case components.BackEsc.Matches(msg):
			if s.state == chatSending {
				return s, nil
			}
			if s.cancelHistory != nil {
				s.cancelHistory()
			}
			return s.chats, nil
		case chatPageUp.Matches(msg):
			s.content.transcript.PageUp()
			return s, nil
		case chatPageDown.Matches(msg):
			s.content.transcript.PageDown()
			return s, nil
		case chatRetry.Matches(msg) && s.state == chatLoadFailed:
			return s, s.loadHistory()
		}
	}
	if s.content.form == nil {
		return s, nil
	}
	_, cmd := s.content.form.Update(msg)
	if s.content.form.State == huh.StateCompleted {
		return s, s.send()
	}
	return s, cmd
}

func (s *chatScreen) send() tea.Cmd {
	target := s.target()
	switch {
	case target.ConnectionID <= 0:
		s.status = "Choose a provider with Ctrl+X and /provider."
		return s.newComposer()
	case target.Model == "":
		s.status = "Choose a model with Ctrl+X and /model."
		return s.newComposer()
	}

	input := contracts.NewMessage{Content: s.draft}
	if target != s.originalTarget() {
		input.Target = &target
	}
	s.state = chatSending
	s.status = "Waiting for reply…"
	s.content.form = nil
	s.updateTranscript()
	return func() tea.Msg {
		messages, err := s.chats.menu.client.SendMessage(s.chats.menu.ctx, s.chats.session.Token, s.chat.ID, input)
		return chatMessageSent{screen: s, messages: messages, err: err}
	}
}

func (s *chatScreen) updateTranscript() {
	var transcript strings.Builder
	for _, message := range s.messages {
		speaker := "Assistant"
		if message.Role == "user" {
			speaker = "You"
		}
		fmt.Fprintf(&transcript, "%s\n%s\n\n", speaker, components.TerminalText(message.Content))
	}
	if s.state == chatSending {
		fmt.Fprintf(&transcript, "You\n%s", components.TerminalText(s.draft))
	}
	s.content.transcript.SetContent(strings.TrimRight(transcript.String(), "\n"))
	s.content.transcript.GotoBottom()
}

func (s *chatScreen) View() components.ScreenView {
	view := components.ScreenView{
		Header:       savedChat{s.chat}.FilterValue(),
		FooterStatus: s.chats.targetLabel(s.target()),
		Status:       s.status,
		Footer:       []components.FooterItem{components.Quit},
		Widget:       &s.content,
		MinBodyRows:  3,
	}
	if s.state != chatSending {
		view.Footer = append(view.Footer, components.BackEsc)
	}
	switch {
	case s.state == chatComposing:
		view.Footer = append(view.Footer, chatSend)
	case s.state == chatLoadFailed:
		view.Footer = append(view.Footer, chatRetry)
	}
	if len(s.messages) > 0 {
		view.Footer = append(view.Footer, chatPageUp, chatPageDown)
	}
	return view
}

// chatContent keeps the composer visible below the scrollable transcript.
type chatContent struct {
	transcript viewport.Model
	form       *components.FittedForm
}

func (c *chatContent) Resize(width, height int) tea.Cmd {
	atBottom := c.transcript.AtBottom()
	formRows := 0
	var cmd tea.Cmd
	if c.form != nil {
		// Huh can add an error row below the input after validation.
		formRows = min(3, height)
		cmd = c.form.Resize(width, formRows)
	}
	c.transcript.SetWidth(width)
	c.transcript.SetHeight(max(0, height-formRows))
	if atBottom {
		c.transcript.GotoBottom()
	}
	return cmd
}

func (c *chatContent) View() string {
	if c.form == nil {
		return c.transcript.View()
	}
	if c.transcript.Height() == 0 {
		return c.form.View()
	}
	return c.transcript.View() + "\n" + c.form.View()
}
