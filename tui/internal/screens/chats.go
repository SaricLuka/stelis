package screens

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

type chatsResult struct {
	screen *chatsScreen
	chats  contracts.Chats
	err    error
}

const newChat components.MenuItem = "+ start new chat"

type savedChat struct{ models.Chat }

func (c savedChat) FilterValue() string {
	// Keep titles on one row and strip controls that can affect the terminal or text direction.
	title := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, c.Title)
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return fmt.Sprintf("Chat #%d", c.ID)
	}
	return title
}

type chatsScreen struct {
	menu    *mainMenu
	token   string
	items   list.Model
	status  string
	confirm *huh.Form
}

func newChatsScreen(menu *mainMenu, token string) *chatsScreen {
	return &chatsScreen{
		menu:   menu,
		token:  token,
		items:  components.NewMenuList([]list.Item{newChat}, 1),
		status: "Loading chats…",
	}
}

func (s *chatsScreen) Init() tea.Cmd {
	return func() tea.Msg {
		chats, err := s.menu.client.ListChats(s.menu.ctx, s.token)
		return chatsResult{screen: s, chats: chats, err: err}
	}
}

func (s *chatsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		const surroundingRows = 7 // Header, spacing, status, and footer.
		s.items.SetSize(msg.Width, max(1, msg.Height-surroundingRows))
	case chatsResult:
		return s.onChatsLoaded(msg)
	}
	if s.confirm != nil {
		return s.updateLogout(msg)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch {
		case components.Back.Matches(key):
			return s, s.askLogout()
		case components.Select.Matches(key):
			if s.items.SelectedItem() == newChat {
				s.status = "Starting a new chat is coming later."
			} else {
				s.status = "Opening saved chats is coming later."
			}
			return s, nil
		}
	}
	var cmd tea.Cmd
	s.items, cmd = s.items.Update(msg)
	return s, cmd
}

func (s *chatsScreen) onChatsLoaded(result chatsResult) (tea.Model, tea.Cmd) {
	if result.screen != s {
		return s, nil
	}
	if errors.Is(result.err, backend.ErrUnauthorized) {
		// If logout is already in flight, the expired session satisfies the user's intent.
		if s.confirm != nil && s.confirm.State == huh.StateCompleted {
			return s.menu, nil
		}
		return &loginScreen{menu: s.menu, status: "Session expired. Sign in again."}, nil
	}
	if result.err != nil {
		s.status = fmt.Sprintf("Unable to load chats (%v).", result.err)
		return s, nil
	}
	items := []list.Item{newChat}
	for _, chat := range result.chats {
		items = append(items, savedChat{chat})
	}
	s.status = ""
	if len(result.chats) == 0 {
		s.status = "No saved chats yet."
	}
	return s, s.items.SetItems(items)
}

func (s *chatsScreen) View() tea.View {
	if s.confirm != nil {
		return s.logoutView().Render()
	}
	body := s.items.View()
	if s.status != "" {
		body += "\n" + s.status
	}
	return (components.ScreenView{
		Header: "Chats",
		Body:   body,
		Footer: []components.FooterItem{components.Quit, components.Back, components.Select, components.ListMove},
	}).Render()
}
