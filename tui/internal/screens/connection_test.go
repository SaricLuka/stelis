package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func TestConnectionCommand(t *testing.T) {
	writes := make(chan contracts.ConnectionSettings, 8)
	deletes := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer session" {
			t.Error("missing session")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api-providers":
			_, _ = w.Write([]byte(`[{"id":2,"name":"Other"},{"id":1,"name":"Example"}]`))
		case "GET /api-connections":
			_, _ = w.Write([]byte(`[{"id":5,"name":"Old","providerId":2}]`))
		case "GET /api-connections/5":
			_, _ = w.Write([]byte(`[{"id":5,"name":"Fresh","providerId":1,"hasToken":true}]`))
		case "POST /api-connections", "PUT /api-connections/5":
			var input contracts.ConnectionSettings
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
			}
			writes <- input
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
			}
			_ = json.NewEncoder(w).Encode(contracts.Connections{{ID: 5, ProviderID: input.ProviderID, Name: input.Name}})
		case "DELETE /api-connections/5":
			deletes <- struct{}{}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()

	m := newTestModel(t)
	m.menu.client = backend.NewClient(server.URL)
	chats := newChatsScreen(m.menu, config.Session{Username: "alex", Token: "session"})
	chat := models.Chat{ID: 7, ConnectionID: 5, Model: "old"}
	chats.onChatsLoaded(chatsResult{screen: chats, chats: contracts.Chats{chat, {ID: 8, ConnectionID: 9}}})
	m.active = chats
	request := func() contracts.ConnectionSettings {
		t.Helper()
		select {
		case input := <-writes:
			return input
		default:
			t.Fatal("missing connection write")
			return contracts.ConnectionSettings{}
		}
	}
	enter := func() { dispatchCommand(m, press(m, tea.KeyEnter)) }
	// Run Huh's field navigation once, leaving the recurring cursor blink timer alone.
	nextField := func() {
		cmd := m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
		m.Update(cmd())
	}

	open := func(action string) {
		openCommands(m, "connection")
		enter()
		expectText(t, m, "New connection")
		expectText(t, m, "Edit connection")
		expectText(t, m, "Delete connection")
		typeText(m, action)
		enter()
	}
	open("new")
	expectText(t, m, "Other")
	typeText(m, "example")
	enter()
	enter()
	expectText(t, m, "Connection name must")
	typeText(m, "Work")
	nextField()
	typeText(m, "secret-key")
	nextField()
	enter()
	expectText(t, m, "Enter your account password")
	typeText(m, "Password1!")
	if content := ansi.Strip(m.View().Content); strings.Contains(content, "secret-key") || strings.Contains(content, "Password1!") {
		t.Fatal("unmasked credential")
	}
	enter()
	expectText(t, m, "Connection saved.")
	if input := request(); input.Name != "Work" || input.ProviderID != 1 || input.Token == nil || *input.Token != "secret-key" || input.Password != "Password1!" {
		t.Fatal("invalid create request")
	}

	target := contracts.ChatTarget{ConnectionID: 5, Model: "old"}
	if err := chats.saveTarget(0, target); err != nil {
		t.Fatal(err)
	}
	edit := func() {
		open("edit")
		expectText(t, m, "Old")
		enter()
		expectText(t, m, "Example (current)")
	}
	edit()
	enter()
	expectText(t, m, "Keep or replace")
	enter()
	expectText(t, m, "Fresh")
	nextField()
	nextField()
	enter()
	if input := request(); input.Name != "Fresh" || input.Token != nil || input.ProviderID != 1 || chats.preferences().Default != target {
		t.Fatal("edit should preserve the saved key and target")
	}

	edit()
	enter()
	typeText(m, "remove")
	enter()
	expectText(t, m, "Saving will remove")
	enter()
	if input := request(); input.Token == nil || *input.Token != "" {
		t.Fatal("remove should send an explicit empty token")
	}

	edit()
	typeText(m, "other")
	enter()
	expectText(t, m, "Changing provider clears")
	nextField()
	nextField()
	enter()
	if input := request(); input.ProviderID != 2 || input.Token != nil || chats.preferences().Default.Model != "" || chats.preferences().Chats[7].ConnectionID != 5 {
		t.Fatal("provider change should reset affected models")
	}

	m.active = newChatScreen(chats, chat)
	open("delete")
	enter()
	expectText(t, m, "permanently deletes")
	enter()
	if len(deletes) != 0 || m.prompt != nil {
		t.Fatal("delete must default to cancel")
	}
	open("delete")
	enter()
	press(m, tea.KeyLeft)
	enter()
	if len(deletes) != 1 || m.active != chats || len(chats.items.Items()) != 2 || chats.preferences().Default.ConnectionID != 0 || len(chats.preferences().Chats) != 0 {
		t.Fatal("deletion should return to the list and clear only affected chats and settings")
	}
	expectText(t, m, "Connection deleted.")
}
