package screens

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func newTestModel(t *testing.T) *model {
	m := New(t.Context(), config.Config{Theme: config.StelisTheme}, func(config.Config) error { return nil })
	m.Init()
	return m
}

func press(m *model, code rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: code})
	return cmd
}

func TestReopenHealthFromMenu(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	first := m.active.(*healthScreen)
	press(m, tea.KeyEsc)
	if m.active != menu || menu.items.SelectedItem() != health {
		t.Fatal("Back should restore the welcome menu and its selection")
	}
	press(m, tea.KeyEnter)
	m.Update(healthResult{first, "old response"})
	if strings.Contains(m.View().Content, "old response") {
		t.Fatal("a response for the previous health check appeared on the new screen")
	}
	m.Update(healthResult{m.active.(*healthScreen), "current response"})
	if !strings.Contains(m.View().Content, "current response") {
		t.Fatal("expected the current health check's response")
	}
}

func TestLoginChecksServerFirst(t *testing.T) {
	m := newTestModel(t)
	menu := m.active
	if press(m, tea.KeyEnter) == nil {
		t.Fatal("selecting Login should start a health check")
	}
	check := m.active.(*loginScreen)
	m.Update(loginHealthChecked{screen: check, err: errors.New("unavailable")})
	if !strings.Contains(m.View().Content, "Retry: Enter") || strings.Contains(m.View().Content, "Password") {
		t.Fatal("failed health check should offer retry and keep credentials form closed")
	}
	if press(m, tea.KeyEnter) == nil || !strings.Contains(m.View().Content, "Checking server health") {
		t.Fatal("expected a new health request")
	}
	m.Update(loginHealthChecked{screen: check})
	if _, ok := m.active.(*loginScreen); !ok {
		t.Fatal("successful health check should open login")
	}

	press(m, tea.KeyEsc)
	press(m, tea.KeyEnter)
	abandoned := m.active.(*loginScreen)
	press(m, tea.KeyEsc)
	m.Update(loginHealthChecked{screen: abandoned})
	if m.active != menu {
		t.Fatal("late health response reopened an abandoned screen")
	}
}

func TestLoginFormValidation(t *testing.T) {
	tests := []struct {
		name     string
		username string
		want     string
	}{
		{name: "empty", want: "Username must contain at least"},
		{name: "surrounding spaces", username: " alex ", want: "Username must contain only"},
		{name: "multiple failures", username: "!", want: "Username must contain at least 3 characters. Username must contain only"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t)
			press(m, tea.KeyEnter)
			m.Update(loginHealthChecked{screen: m.active.(*loginScreen)})
			m.Update(tea.PasteMsg{Content: tt.username})
			press(m, tea.KeyEnter)
			if !strings.Contains(m.View().Content, tt.want) {
				t.Fatalf("expected username validation message %q", tt.want)
			}
		})
	}
}

func TestLoginSendsPasswordAsEntered(t *testing.T) {
	want := contracts.Credentials{Username: "alex", Password: " GoodPassword1! "}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got contracts.Credentials
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || got != want {
			t.Error("expected the login request to preserve the entered credentials")
		}
		_, _ = w.Write([]byte(`{"sessionToken":"sample-token"}`))
	}))
	defer server.Close()

	m := newTestModel(t)
	m.active.(*mainMenu).client = backend.NewClient(server.URL)
	press(m, tea.KeyEnter)
	m.Update(loginHealthChecked{screen: m.active.(*loginScreen)})
	m.Update(tea.PasteMsg{Content: want.Username})
	m.Update(huh.NextField())
	m.Update(tea.PasteMsg{Content: want.Password})

	for cmd := press(m, tea.KeyEnter); cmd != nil; {
		msg := cmd()
		if result, ok := msg.(loginCompleted); ok {
			if result.err != nil || result.token.SessionToken != "sample-token" {
				t.Fatalf("login did not complete successfully: %v", result.err)
			}
			return
		}
		_, cmd = m.Update(msg)
	}
	t.Fatal("expected the password field to submit the login form")
}

func TestLoginFlowerFollowsFocus(t *testing.T) {
	m := newTestModel(t)
	press(m, tea.KeyEnter)
	m.Update(loginHealthChecked{screen: m.active.(*loginScreen)})

	check := func(wantUsername bool) {
		t.Helper()
		view := m.View().Content
		username, _, found := strings.Cut(view, "Password")
		if !found || strings.Count(view, theme.FlowerPrompt) != 1 || strings.Contains(username, theme.FlowerPrompt) != wantUsername {
			t.Fatalf("unexpected login focus indicator:\n%s", view)
		}
	}
	check(true)
	m.Update(tea.PasteMsg{Content: "alex"})
	m.Update(huh.NextField())
	check(false)
	m.Update(huh.PrevField())
	check(true)
}

func TestSavedChatsAndLogout(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	chats := newChatsScreen(menu, "sample-token")
	m.active = chats

	page := contracts.Chats{{ID: 51, Title: "Saved chat"}, {ID: 50}}
	m.Update(chatsResult{screen: chats, chats: page})
	items := chats.items.Items()
	if len(items) != 3 || items[0] != newChat || items[1].FilterValue() != "Saved chat" {
		t.Fatal("expected new chat followed by the saved chats")
	}
	chats.items.Select(2)

	press(m, tea.KeyEsc)
	if chats.confirm == nil || chats.logoutView().Footer != nil || strings.Contains(m.View().Content, components.Quit.String()) {
		t.Fatal("expected a logout prompt with no footer")
	}
	cmd := press(m, tea.KeyEnter)
	for cmd != nil {
		_, cmd = m.Update(cmd())
	}
	if m.active != chats || chats.confirm != nil || chats.items.SelectedItem().FilterValue() != "Chat #50" {
		t.Fatal("declining logout must preserve selection")
	}
	press(m, tea.KeyEsc)
	chats.confirm.State = huh.StateCompleted
	m.Update(logoutCompleted{screen: chats, err: errors.New("request failed")})
	if m.active != chats || chats.confirm != nil || !strings.Contains(m.View().Content, "Unable to log out") {
		t.Fatal("logout failure must return to the chat list and show the error")
	}
	press(m, tea.KeyEsc)
	chats.confirm.State = huh.StateCompleted
	m.Update(logoutCompleted{screen: chats, err: backend.ErrUnauthorized})
	m.Update(chatsResult{screen: chats, chats: page})
	if m.active != menu {
		t.Fatal("expected closed session and ignored late chat response")
	}
}

func TestEmptyListAndExpiredSession(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	chats := newChatsScreen(menu, "sample-token")
	m.active = chats

	m.Update(chatsResult{screen: chats, chats: contracts.Chats{}})
	if len(chats.items.Items()) != 1 || !strings.Contains(m.View().Content, "No saved chats yet.") {
		t.Fatal("expected an empty chat list with the new chat action")
	}

	m.Update(chatsResult{screen: chats, err: backend.ErrUnauthorized})
	check := m.active.(*loginScreen)
	m.Update(loginHealthChecked{screen: check})
	if _, ok := m.active.(*loginScreen); !ok || !strings.Contains(m.View().Content, "Sign in again.") {
		t.Fatal("expired session should return to login")
	}
}

func TestSavedChatTitle(t *testing.T) {
	chat := savedChat{models.Chat{ID: 9, Title: " First\r\nchat\x1b\x07\u202e "}}
	if got := chat.FilterValue(); got != "First chat" {
		t.Fatalf("unsafe or unexpected chat title: %q", got)
	}
}
