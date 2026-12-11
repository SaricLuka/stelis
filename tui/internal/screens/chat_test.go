package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func TestChatWorkflowPersistsDefaultsAndOverrides(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer session" {
			t.Error("chat request lacks session")
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /chats":
			_, _ = w.Write([]byte(`[]`))
		case "GET /api-connections":
			_, _ = w.Write([]byte(`[{"id":11,"providerId":1,"name":"Personal"},{"id":22,"providerId":2,"name":"Work"}]`))
		case "GET /api-providers":
			_, _ = w.Write([]byte(`[{"id":1,"name":"Provider A"},{"id":2,"name":"Provider B"}]`))
		case "GET /chats/connections/11/models":
			_, _ = w.Write([]byte(`[{"id":"default-model","name":"Default model"}]`))
		case "POST /chats":
			var settings contracts.ChatSettings
			if err := json.NewDecoder(r.Body).Decode(&settings); err != nil ||
				settings.ConnectionID != 11 || settings.Model != "default-model" {
				t.Errorf("create received unexpected settings: %+v, %v", settings, err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`[{"id":7,"connectionId":11,"model":"default-model","title":"Test chat"}]`))
		case "GET /chats/7/messages":
			_, _ = w.Write([]byte(`[{"id":1,"role":"assistant","content":"Saved message"}]`))
		case "POST /chats/7/messages":
			var message contracts.NewMessage
			want := contracts.ChatTarget{ConnectionID: 22, Model: "other/model"}
			if err := json.NewDecoder(r.Body).Decode(&message); err != nil ||
				message.Content != "Hello" || message.Target == nil || *message.Target != want {
				t.Errorf("unexpected message with override: %+v, %v", message, err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`[{"id":2,"role":"user","content":"Hello"},{"id":3,"role":"assistant","content":"Test reply"}]`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	file := config.File(filepath.Join(t.TempDir(), "tui.json"))
	settings, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	m := New(t.Context(), settings, file.Save)
	menu := m.active.(*mainMenu)
	menu.client = backend.NewClient(server.URL)
	chats := newChatsScreen(menu, config.Session{Username: "alex", Token: "session"})
	m.active = chats
	loadChats := chats.Init()
	if cmd := press(m, tea.KeyEnter); cmd != nil || m.active != chats ||
		!strings.Contains(m.View().Content, "/default-provider") {
		t.Fatal("starting before defaults are set should show the provider command and stay on Chats")
	}

	run := func(text string) tea.Cmd {
		t.Helper()
		openCommands(m, text)
		return m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	pick := func(text string, index int) {
		t.Helper()
		open := run(text)
		if open == nil {
			t.Fatalf("%s did not open a picker", text)
		}
		load := m.route(open())
		if load == nil {
			t.Fatalf("%s did not load choices", text)
		}
		m.Update(load())
		for range index {
			press(m, tea.KeyDown)
		}
		press(m, tea.KeyEnter)
	}
	openProvider := run("default-provider")
	if openProvider == nil {
		t.Fatal("default-provider should be available while chats are loading")
	}
	loadProviders := m.route(openProvider())
	picker := m.active
	m.Update(loadChats())
	if m.active != picker || chats.state != chatsReady {
		t.Fatal("loading the chat list should preserve the picker and finish loading")
	}
	m.Update(loadProviders())
	press(m, tea.KeyEnter)
	pick("default-model", 0)
	if _, footer, _ := strings.Cut(m.View().Content, "Commands: Ctrl+X"); !strings.Contains(footer, "Default: Personal · model default-model") {
		t.Fatal("expected the default connection name and model after the footer shortcuts")
	}
	create := m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	if create == nil {
		t.Fatal("configured defaults should allow starting a chat")
	}
	load := m.route(create())
	m.Update(load())
	chat := m.active.(*chatScreen)
	if !strings.Contains(m.View().Content, "Saved message") {
		t.Fatal("expected saved history in the transcript")
	}

	pick("provider", 1)
	if got := chat.target(); got.ConnectionID != 22 || got.Model != "" {
		t.Fatalf("switching provider should clear the old model: %+v", got)
	}
	run("model other/model")
	if _, footer, _ := strings.Cut(m.View().Content, "Commands: Ctrl+X"); !strings.Contains(footer, "Work · model other/model") {
		t.Fatal("expected the current connection name and model after the footer shortcuts")
	}
	m.Update(tea.PasteMsg{Content: "Hello"})
	for cmd := m.route(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil; {
		msg := cmd()
		if sent, ok := msg.(chatMessageSent); ok {
			m.Update(sent)
			break
		}
		cmd = m.route(msg)
	}
	if view := m.View().Content; !strings.Contains(view, "Test reply") || !strings.Contains(view, "Hello") {
		t.Fatalf("expected the completed turn in chat:\n%s", view)
	}

	saved, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	preferences := saved.Accounts["alex"]
	if preferences.Default != (contracts.ChatTarget{ConnectionID: 11, Model: "default-model"}) ||
		preferences.Chats[7] != (contracts.ChatTarget{ConnectionID: 22, Model: "other/model"}) {
		t.Fatalf("wrong saved preferences: %+v", preferences)
	}

	menu.settings = saved
	press(m, tea.KeyEsc)
	press(m, tea.KeyDown)
	load = m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(load())
	reopened := m.active.(*chatScreen)
	if reopened == chat || reopened.target() != preferences.Chats[7] {
		t.Fatal("reopening should apply saved selections to a fresh screen")
	}
}
