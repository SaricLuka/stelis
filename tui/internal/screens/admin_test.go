package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func TestAdminCommandAccess(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
		admin  bool
	}{
		{"admin", 200, `{"userId":1,"sessionId":2,"role":"admin"}`, true},
		{"user", 200, `{"userId":1,"sessionId":2,"role":"user"}`, false},
		{"failed lookup", 500, "", false},
		{"expired", 401, "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/health":
					_, _ = w.Write([]byte(`{"version":"test"}`))
				case "/chats":
					_, _ = w.Write([]byte("[]"))
				case "/auth/session":
					if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer session" {
						t.Error("expected authenticated session lookup")
					}
					w.WriteHeader(test.status)
					_, _ = w.Write([]byte(test.body))
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			defer server.Close()
			m := newTestModel(t)
			m.menu.client = backend.NewClient(server.URL)
			m.active = newChatsScreen(m.menu, config.Session{Token: "session"})
			m.Update(m.active.Init()())
			dispatchCommand(m, openCommands(m, "connection"))
			if test.status == 401 {
				if _, ok := m.active.(*loginScreen); !ok {
					t.Fatal("expected login after expired session")
				}
				return
			}
			expectText(t, m, "/connection")
			if !test.admin {
				press(m, tea.KeyRight)
				expectText(t, m, "/connection")
				if strings.Contains(m.View().Content, "1/2") || strings.Contains(m.View().Content, "admin 2/2") {
					t.Fatal("only admins should see command pages")
				}
				return
			}
			expectText(t, m, "user 1/2")
			expectText(t, m, "Page: ←/→")
			press(m, tea.KeyRight)
			expectText(t, m, "admin 2/2")
			expectText(t, m, "/add-provider")
			expectText(t, m, "/users")
			typeText(m, "connection")
			expectText(t, m, "No matching commands.")
			press(m, tea.KeyLeft)
			expectText(t, m, "user 1/2")
			typeText(m, "users")
			expectText(t, m, "No matching commands.")
			m.menu.settings.CompactFooter = true
			press(m, tea.KeyLeft)
			expectText(t, m, "admin 2/2")
			if strings.Contains(m.View().Content, "Page:") {
				t.Fatal("compact footer should hide shortcut labels")
			}
			press(m, tea.KeyRight)
			expectText(t, m, "user 1/2")
		})
	}
}

func TestAdminCommands(t *testing.T) {
	var demoted atomic.Bool
	writes := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer session" {
			t.Error("missing session")
		}
		path := r.Method + " " + r.URL.Path
		switch path {
		case "GET /auth/session":
			role := "admin"
			if demoted.Load() {
				role = "user"
			}
			_ = json.NewEncoder(w).Encode(contracts.SessionInfo{UserID: 7, SessionID: 42, Role: role})
		case "GET /admin/users":
			_, _ = w.Write([]byte(`[{"id":7,"username":"alex","roleId":1},{"id":9,"username":"sam","roleId":2}]`))
		case "GET /admin/roles":
			_, _ = w.Write([]byte(`[{"id":1,"name":"admin"},{"id":2,"name":"user"}]`))
		case "GET /admin/users/7/sessions":
			_, _ = w.Write([]byte(`[{"id":42,"expiresAt":"2030-01-02T15:04:05Z"}]`))
		case "GET /api-protocols":
			_, _ = w.Write([]byte(`[{"id":3,"name":"openai"}]`))
		case "POST /api-providers":
			var settings contracts.ProviderSettings
			want := contracts.ProviderSettings{Name: "Local", BaseURL: "https://example.com/v1", ProtocolID: 3}
			if err := json.NewDecoder(r.Body).Decode(&settings); err != nil || settings != want {
				t.Errorf("invalid provider: %+v", settings)
			}
			writes <- path
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`[{"id":4,"name":"Local","protocolId":3}]`))
		case "PUT /admin/users/7/role":
			demoted.Store(true)
			var role contracts.UserRole
			if err := json.NewDecoder(r.Body).Decode(&role); err != nil || role.RoleID != 2 {
				t.Errorf("invalid role: %+v", role)
			}
			writes <- path
			w.WriteHeader(http.StatusNoContent)
		case "DELETE /admin/users/9", "DELETE /admin/sessions/42":
			writes <- path
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s", path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	m := newTestModel(t)
	m.menu.client = backend.NewClient(server.URL)
	session := config.Session{Username: "alex", Token: "session"}
	m.menu.settings.Session = &session
	chats := newChatsScreen(m.menu, session)
	m.active = chats
	enter := func() { dispatchCommand(m, press(m, tea.KeyEnter)) }
	confirm := func() {
		press(m, tea.KeyLeft)
		enter()
	}
	openAdmin := func(name string) {
		dispatchCommand(m, openCommands(m))
		expectText(t, m, "user 1/2")
		press(m, tea.KeyRight)
		expectText(t, m, "admin 2/2")
		typeText(m, name)
		enter()
	}
	userAction := func(name, action string) {
		openAdmin("users")
		expectText(t, m, "alex · admin (you)")
		typeText(m, name)
		enter()
		typeText(m, action)
		enter()
	}
	openAdmin("add-provider")
	expectText(t, m, "openai")
	press(m, tea.KeyEsc)
	expectText(t, m, "admin 2/2")
	typeText(m, "add-provider")
	enter()
	enter()
	enter()
	expectText(t, m, "Provider name must")
	m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	if m.prompt != nil || m.active != chats {
		t.Fatal("Ctrl+X should close a command form without saving")
	}
	checkRequests(t, writes)
	openAdmin("add-provider")
	enter()
	typeText(m, "Local")
	// Advance once without dispatching the next field's recurring cursor timer.
	next := m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(next())
	enter()
	expectText(t, m, "Provider URL must")
	typeText(m, "https://example.com/v1")
	enter()
	expectText(t, m, "Provider added.")
	checkRequests(t, writes, "POST /api-providers")

	userAction("sam", "delete")
	enter()
	checkRequests(t, writes)
	userAction("sam", "delete")
	confirm()
	expectText(t, m, "User deleted.")
	checkRequests(t, writes, "DELETE /admin/users/9")

	userAction("alex", "change")
	enter()
	expectText(t, m, "lose administrator access")
	confirm()
	expectText(t, m, "Role changed.")
	checkRequests(t, writes, "PUT /admin/users/7/role")
	dispatchCommand(m, openCommands(m, "users"))
	expectText(t, m, "No matching commands.")
	press(m, tea.KeyEsc)

	demoted.Store(false)
	userAction("alex", "sessions")
	expectText(t, m, "(current)")
	enter()
	confirm()
	checkRequests(t, writes, "DELETE /admin/sessions/42")
	if m.active != m.menu || m.menu.settings.Session != nil {
		t.Fatal("revoking the current session should clear it and return to the menu")
	}
}
