package screens

import (
	"errors"
	"fmt"
	"maps"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

type chatsResult struct {
	screen      *chatsScreen
	chats       contracts.Chats
	connections contracts.Connections
	err         error
}

const newChat components.MenuItem = "+ start new chat"

type savedChat struct{ models.Chat }

func (c savedChat) FilterValue() string {
	title := components.TerminalLine(c.Title)
	if title == "" {
		return fmt.Sprintf("Chat #%d", c.ID)
	}
	return title
}

type chatsState uint8

const (
	chatsUnopened chatsState = iota
	chatsLoading
	chatsReady
)

type chatsScreen struct {
	menu            *mainMenu
	session         config.Session
	items           components.MenuList
	status          string
	confirm         *components.FittedForm
	state           chatsState
	sessionStatus   string
	connectionNames map[int64]string
}

func newChatsScreen(menu *mainMenu, session config.Session) *chatsScreen {
	return &chatsScreen{
		menu:            menu,
		session:         session,
		items:           components.NewMenuList([]list.Item{newChat}, menu.appearance, components.ListMove),
		connectionNames: make(map[int64]string),
	}
}

func (s *chatsScreen) commandScreen() command.Screen {
	if s.confirm != nil {
		return command.Logout
	}
	return command.Chats
}

func (s *chatsScreen) Init() tea.Cmd {
	if s.state != chatsUnopened {
		return nil
	}
	s.state = chatsLoading
	defaultConnection := s.preferences().Default.ConnectionID
	return func() tea.Msg {
		chats, err := s.menu.client.ListChats(s.menu.ctx, s.session.Token)
		result := chatsResult{screen: s, chats: chats, err: err}
		if err == nil && (defaultConnection > 0 || len(chats) > 0) {
			// A connection-name lookup failure still allows access to chat history.
			result.connections, _ = s.menu.client.ListConnections(s.menu.ctx, s.session.Token)
		}
		return result
	}
}

func (s *chatsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case chatsResult:
		return s.onChatsLoaded(msg)
	case adminChanged:
		if msg.screen != s {
			return s, nil
		}
		if msg.logout {
			return s.finishLogout(), nil
		}
		s.status = msg.status
		return s, nil
	case chatsDeleted:
		return s.onChatsDeleted(msg)
	case connectionChanged:
		if msg.origin != s {
			return s, nil
		}
		return s.onConnectionChanged(msg)
	case chatChoicesUnauthorized:
		if msg.origin == s {
			return s.expiredSession(msg.err), nil
		}
		return s, nil
	}
	if s.confirm != nil {
		return s.updateLogout(msg)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch {
		case components.Back.Matches(key):
			return s, s.askLogout()
		case components.Select.Matches(key):
			switch item := s.items.SelectedItem().(type) {
			case savedChat:
				return newChatScreen(s, item.Chat), nil
			case components.MenuItem:
				return s.openDraft(), nil
			}
		}
	}
	return s, s.items.Update(msg)
}

func (s *chatsScreen) onChatsLoaded(result chatsResult) (screen, tea.Cmd) {
	if result.screen != s {
		return s, nil
	}
	s.state = chatsReady
	if errors.Is(result.err, backend.ErrUnauthorized) {
		// If logout is already in flight, the expired session satisfies the user's intent.
		if s.confirm != nil && s.confirm.State == huh.StateCompleted {
			return s.finishLogout(), nil
		}
		return s.expiredSession(result.err), nil
	}
	if result.err != nil {
		s.status = fmt.Sprintf("Unable to load chats (%v).", result.err)
		return s, nil
	}
	for _, connection := range result.connections {
		if _, known := s.connectionNames[connection.ID]; !known {
			s.connectionNames[connection.ID] = connection.Name
		}
	}
	items := []list.Item{newChat}
	for _, chat := range result.chats {
		items = append(items, savedChat{chat})
	}
	if len(result.chats) == 0 && s.status == "" {
		s.status = "No saved chats yet."
	}
	return s, s.items.SetItems(items)
}

func (s *chatsScreen) expiredSession(reason error) screen {
	status := "Session expired. Sign in again."
	if reason != backend.ErrUnauthorized {
		status = reason.Error()
	}
	if err := s.forgetSession(); err != nil {
		status += " Unable to remove the saved session."
	}
	return &loginScreen{menu: s.menu, status: status}
}

func (s *chatsScreen) openDraft() screen {
	target := s.preferences().Default
	switch {
	case target.ConnectionID <= 0 || target.Model == "":
		s.status = "Ctrl+X → /default-chat to choose a connection and model."
	case s.state != chatsLoading:
		return newChatScreen(s, models.Chat{ConnectionID: target.ConnectionID, Model: target.Model, Title: "New chat"})
	}
	return s
}

func (s *chatsScreen) addChat(chat models.Chat) tea.Cmd {
	s.status = ""
	items := append([]list.Item{newChat, savedChat{chat}}, s.items.Items()[1:]...)
	return s.items.SetItems(items)
}

func (s *chatsScreen) preferences() config.ChatPreferences {
	return s.menu.settings.Accounts[s.session.Username]
}

func (s *chatsScreen) copyPreferences() config.ChatPreferences {
	prefs := s.preferences()
	chats := make(map[int64]contracts.ChatTarget, len(prefs.Chats))
	maps.Copy(chats, prefs.Chats)
	prefs.Chats = chats
	return prefs
}

func (s *chatsScreen) saveTarget(chatID int64, target contracts.ChatTarget) error {
	updated := s.menu.settings.WithChatTarget(s.session.Username, chatID, target)
	if err := s.menu.saveSettings(updated); err != nil {
		return err
	}
	if chatID == 0 {
		s.status = ""
	}
	return nil
}

func (s *chatsScreen) targetLabel(target contracts.ChatTarget) string {
	name := components.TerminalLine(s.connectionNames[target.ConnectionID])
	if name == "" {
		name = "Connection name unavailable"
	}
	model := target.Model
	if model == "" {
		model = "unset"
	}
	return fmt.Sprintf("%s · model %s", name, components.TerminalText(model))
}

func (s *chatsScreen) commands() (command.Catalog, command.AdminLoader) {
	if s.confirm != nil {
		return nil, nil
	}
	menu := chatMenu{chats: s}
	return command.Catalog{menu.defaultCommand(), menu.connectionCommand(), s.chatCommand()}, s.adminCommands
}

func (s *chatsScreen) chatCommand() command.Command {
	return command.Command{
		Name: "chat", Description: "Manage saved chats.",
		Open: func(command.Catalog) command.Output {
			return command.Output{Heading: "Manage chats", Choices: []command.Choice{
				{Label: "Delete chat", Select: s.selectChatsToDelete},
			}}
		},
	}
}

func (s *chatsScreen) View() components.ScreenView {
	if s.confirm != nil {
		return s.logoutView()
	}
	status := s.status
	if status == "" && s.state == chatsLoading {
		status = "Loading chats…"
	}
	var footerStatus string
	if target := s.preferences().Default; target.ConnectionID > 0 {
		footerStatus = "Default: " + s.targetLabel(target)
	}
	return components.ScreenView{
		Header:       "Chats",
		Status:       strings.TrimSpace(status + "\n" + s.sessionStatus),
		Footer:       []components.FooterItem{components.Quit, components.Back, components.Select, components.ListMove},
		FooterStatus: footerStatus,
		Widget:       &s.items,
	}
}

// Apply the same list and preference changes for explicit deletes and
// chats deleted by the database when their connection is removed.
func (s *chatsScreen) applyChatChanges(prefs config.ChatPreferences, removed map[int64]bool) tea.Cmd {
	before := s.preferences()
	for id := range removed {
		delete(prefs.Chats, id)
	}
	if prefs.Default != before.Default || !maps.Equal(prefs.Chats, before.Chats) {
		// The server already applied the change. Keep the new targets in memory
		// even if writing the settings file fails.
		s.menu.settings = s.menu.settings.WithChatPreferences(s.session.Username, prefs)
		if err := s.menu.save(s.menu.settings); err != nil {
			s.sessionStatus = "Unable to save updated chat preferences."
		}
	}
	if len(removed) == 0 {
		return nil
	}
	items := []list.Item{newChat}
	for _, item := range s.items.Items() {
		if chat, ok := item.(savedChat); ok && !removed[chat.ID] {
			items = append(items, chat)
		}
	}
	s.items.ResetSelected()
	return s.items.SetItems(items)
}
