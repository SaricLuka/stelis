package screens

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

var (
	chatScrollUp   = components.NewShortcut("Older messages", "↑/PgUp", "up", "pgup")
	chatScrollDown = components.NewShortcut("Newer messages", "↓/PgDn", "down", "pgdown")
	chatRetry      = components.NewShortcut("Retry", "Enter", "enter")
	chatSend       = components.NewShortcut("Send", "Enter", "enter")
)

type chatHistoryLoaded struct {
	screen   *chatScreen
	messages contracts.Messages
	err      error
}

type chatMessageSent struct {
	created  models.Chat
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
	replySpinner  spinner.Model
	sentAt        time.Time
}

func newChatScreen(chats *chatsScreen, chat models.Chat) *chatScreen {
	transcript := viewport.New(viewport.WithWidth(1), viewport.WithHeight(1))
	return &chatScreen{chats: chats, chat: chat, content: chatContent{transcript: transcript}}
}

func (*chatScreen) commandScreen() command.Screen { return command.Chat }

func (s *chatScreen) commands() (command.Catalog, command.AdminLoader) {
	menu := chatMenu{chats: s.chats, active: s}
	return command.Catalog{menu.providerCommand(), menu.modelCommand(), menu.connectionCommand()}, nil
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
	if s.chat.ID == 0 {
		return s.newComposer()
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
	case appearanceChanged:
		s.content.setTranscript(s.transcriptMessages())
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
	case spinner.TickMsg:
		if s.state != chatSending || msg.ID != s.replySpinner.ID() {
			return s, nil
		}
		var cmd tea.Cmd
		s.replySpinner, cmd = s.replySpinner.Update(msg)
		s.status = fmt.Sprintf("%s %s", s.replySpinner.View(), msg.Time.Sub(s.sentAt).Truncate(time.Second))
		return s, cmd
	case chatMessageSent:
		return s.onMessageSent(msg)
	case connectionChanged:
		if msg.origin != s {
			return s, nil
		}
		return s.chats.onConnectionChanged(msg)
	case chatChoicesUnauthorized:
		if msg.origin == s {
			return s.chats.expiredSession(msg.err), nil
		}
		return s, nil
	case tea.MouseWheelMsg:
		s.content.transcript, _ = s.content.transcript.Update(msg)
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
		case chatScrollUp.Matches(msg):
			if msg.Code == tea.KeyPgUp {
				s.content.transcript.PageUp()
			} else {
				s.content.transcript.ScrollUp(1)
			}
			return s, nil
		case chatScrollDown.Matches(msg):
			if msg.Code == tea.KeyPgDown {
				s.content.transcript.PageDown()
			} else {
				s.content.transcript.ScrollDown(1)
			}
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

func (s *chatScreen) onMessageSent(msg chatMessageSent) (screen, tea.Cmd) {
	if msg.screen != s || s.state != chatSending {
		return s, nil
	}
	if errors.Is(msg.err, backend.ErrUnauthorized) {
		return s.chats.expiredSession(msg.err), nil
	}
	var add tea.Cmd
	// Creation and sending are separate requests. Reuse the new ID on retry
	// even when the provider rejected the first message.
	if msg.created.ID != 0 {
		s.chat = msg.created
		add = s.chats.addChat(msg.created)
	}
	switch {
	case s.chat.ID == 0 && msg.err != nil:
		s.status = fmt.Sprintf("Unable to start chat (%v).", msg.err)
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
	return s, tea.Batch(add, cmd)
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
	s.sentAt = time.Now()
	s.replySpinner = spinner.New(spinner.WithSpinner(spinner.MiniDot))
	s.status = s.replySpinner.View() + " 0s"
	s.content.form = nil
	s.updateTranscript()
	id := s.chat.ID
	client, ctx, token := s.chats.menu.client, s.chats.menu.ctx, s.chats.session.Token
	return tea.Batch(s.replySpinner.Tick, func() tea.Msg {
		result := chatMessageSent{screen: s}
		if id == 0 {
			result.created, result.err = client.CreateChat(ctx, token, contracts.ChatSettings{ChatTarget: target})
			if result.err != nil {
				return result
			}
			id = result.created.ID
		}
		result.messages, result.err = client.SendMessage(ctx, token, id, input)
		return result
	})
}

func (s *chatScreen) updateTranscript() {
	s.content.setTranscript(s.transcriptMessages())
	s.content.transcript.GotoBottom()
}

func (s *chatScreen) transcriptMessages() []string {
	appearance := s.chats.menu.appearance
	user := appearance.Accent().Render("> user:")
	assistant := appearance.SecondaryAccent().Render("> assistant:")
	messages := make([]string, 0, len(s.messages)+1)
	appendMessage := func(label, content string) {
		messages = append(messages, label+" "+strings.Trim(components.TerminalText(content), "\n"))
	}
	for _, message := range s.messages {
		label := assistant
		if message.Role == "user" {
			label = user
		}
		appendMessage(label, message.Content)
	}
	if s.state == chatSending {
		appendMessage(user, s.draft)
	}
	return messages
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
		view.Footer = append(view.Footer, chatScrollUp, chatScrollDown)
	}
	return view
}

// chatContent keeps the composer visible below the scrollable transcript.
type chatContent struct {
	transcript viewport.Model
	messages   []string
	form       *components.FittedForm
}

func (c *chatContent) setTranscript(messages []string) {
	c.messages = messages
	wrapped := make([]string, len(messages))
	for i, message := range messages {
		wrapped[i] = wrapChatMessage(message, c.transcript.Width())
	}
	c.transcript.SetContent(strings.Join(wrapped, "\n\n"))
}

func wrapChatMessage(text string, width int) string {
	const sidePadding = 4
	padding := min(sidePadding, (width-1)/2)
	margin := strings.Repeat(" ", padding)
	width -= 2 * padding
	var wrapped strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			wrapped.WriteByte('\n')
		}
		columns, spaces := 0, 0
		for j, word := range strings.Split(line, " ") {
			if j > 0 {
				spaces++
			}
			if word == "" {
				continue
			}
			wordWidth := ansi.StringWidth(word)
			if columns > 0 && columns+spaces+wordWidth > width {
				wrapped.WriteByte('\n')
				columns, spaces = 0, 0
			}
			if columns == 0 {
				wrapped.WriteString(margin)
			}
			spaces = min(spaces, max(0, width-columns-wordWidth))
			wrapped.WriteString(strings.Repeat(" ", spaces))
			columns += spaces
			spaces = 0

			// A word wider than the space between the margins has to wrap.
			if wordWidth > width {
				word = ansi.Hardwrap(word, width, true)
				wordWidth = ansi.StringWidth(word[strings.LastIndexByte(word, '\n')+1:])
				word = strings.ReplaceAll(word, "\n", "\n"+margin)
			}
			wrapped.WriteString(word)
			columns += wordWidth
		}
	}
	return wrapped.String()
}

func (c *chatContent) Resize(width, height int) tea.Cmd {
	formRows := 0
	var cmd tea.Cmd
	if c.form != nil {
		// Huh can add an error row below the input after validation.
		formRows = min(3, max(1, height-1))
		cmd = c.form.Resize(width, formRows)
	}
	transcriptRows := height - formRows
	if c.transcript.Width() == width && c.transcript.Height() == transcriptRows {
		return cmd
	}
	atBottom := c.transcript.AtBottom()
	offset := c.transcript.YOffset()
	widthChanged := c.transcript.Width() != width
	c.transcript.SetWidth(width)
	c.transcript.SetHeight(transcriptRows)
	if widthChanged {
		c.setTranscript(c.messages)
	}
	if atBottom {
		c.transcript.GotoBottom()
	} else {
		// Rewrapping can reduce the maximum offset even when viewing older messages.
		c.transcript.SetYOffset(offset)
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
