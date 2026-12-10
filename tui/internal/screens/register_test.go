package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func TestRegisterIsLastMenuOption(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	var labels []string
	for _, item := range menu.items.Items() {
		labels = append(labels, item.FilterValue())
	}
	if !slices.Equal(labels, []string{"Login", "Check health", "Settings", "Register"}) {
		t.Fatalf("unexpected menu choices %v", labels)
	}

	resizeScreen(m, 80, 3)
	press(m, tea.KeyUp)
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"Register") {
		t.Fatal("Register should stay visible when selected on a short terminal")
	}
	press(m, tea.KeyEnter)
	if m.active.commandScreen() != command.Register {
		t.Fatal("selecting Register should open its form directly")
	}
	resizeScreen(m, 80, 24)
	openCommands(m)
	if m.prompt == nil || !strings.Contains(m.View().Content, "/help") {
		t.Fatal("expected global commands on the registration form")
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyEsc)
	if m.active != menu || menu.items.SelectedItem() != register {
		t.Fatal("Back should restore the menu and its Register selection")
	}
}

func TestRegisterFormValidation(t *testing.T) {
	tests := []struct {
		name   string
		fields []string
		want   string
	}{
		{name: "username", fields: []string{"!"}, want: "Username must contain at least 3 characters."},
		{name: "password", fields: []string{"alex", "weak"}, want: "Password must contain at least one uppercase letter"},
		{name: "confirmation", fields: []string{"alex", "GoodPassword1!", "OtherPassword1!"}, want: "Passwords must match."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t)
			press(m, tea.KeyUp)
			press(m, tea.KeyEnter)
			advanceRegistration(m, tt.fields...)
			press(m, tea.KeyEnter)
			s := m.active.(*registerScreen)
			view := m.View().Content
			if s.cancel != nil || !strings.Contains(view, tt.want) {
				t.Fatalf("expected registration to show %q and block submission", tt.want)
			}
			if strings.Contains(view, "GoodPassword1!") || strings.Contains(view, "OtherPassword1!") {
				t.Fatal("both password fields should be masked")
			}
		})
	}
}

func TestRegisterRetriesAndReturnsToLogin(t *testing.T) {
	const username, password = "alex", " GoodPassword1! "
	statuses := []int{http.StatusConflict, http.StatusInternalServerError, http.StatusNoContent}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/auth/register" ||
			r.Header.Get("Authorization") != "" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected an unauthenticated JSON registration request")
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 2 ||
			body["username"] != username || body["password"] != password {
			t.Error("registration should send the two credentials exactly as entered")
		}
		index := requests.Add(1) - 1
		if index >= int32(len(statuses)) {
			t.Error("unexpected extra registration request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		status := statuses[index]
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			_, _ = w.Write([]byte("private server details"))
		}
	}))
	defer server.Close()

	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	menu.client = backend.NewClient(server.URL)
	press(m, tea.KeyUp)
	press(m, tea.KeyEnter)
	s := m.active.(*registerScreen)
	m.Update(tea.PasteMsg{Content: username})
	for _, want := range []string{"Username already taken.", "Unable to register", "Account created. Select Login to sign in."} {
		m.Update(huh.NextField())
		advanceRegistration(m, password, password)
		submit := registrationRequest(t, m)
		if cmd := press(m, tea.KeyEnter); cmd != nil {
			t.Fatal("Enter should not submit again while registration is pending")
		}
		m.Update(submit())
		view := m.View().Content
		if !strings.Contains(view, want) || strings.Contains(view, "private server details") {
			t.Fatalf("expected a safe registration outcome containing %q", want)
		}
		if m.active == s && (s.username != username || strings.Contains(view, "**")) {
			t.Fatal("retry should preserve the username and clear both password fields")
		}
	}
	if m.active != menu || menu.items.SelectedItem() != login {
		t.Fatal("success should return to the menu with Login highlighted")
	}
}

func TestRegisterIgnoresResultAfterBack(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer server.Close()
	defer close(release)

	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	menu.client = backend.NewClient(server.URL)
	press(m, tea.KeyUp)
	press(m, tea.KeyEnter)
	advanceRegistration(m, "alex", "GoodPassword1!", "GoodPassword1!")
	submit := registrationRequest(t, m)
	result := make(chan tea.Msg, 1)
	go func() { result <- submit() }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("registration request did not reach the server")
	}

	press(m, tea.KeyEsc)
	press(m, tea.KeyEnter)
	reopened := m.active.(*registerScreen)
	select {
	case msg := <-result:
		if msg.(registerCompleted).err == nil {
			t.Fatal("Back should cancel the registration request")
		}
		m.Update(msg)
	case <-time.After(3 * time.Second):
		t.Fatal("registration request did not stop after Back")
	}
	if m.active != reopened || reopened.status != "" || reopened.username != "" {
		t.Fatal("late registration results should leave the reopened form alone")
	}
}

func advanceRegistration(m *model, fields ...string) {
	for i, value := range fields {
		if i > 0 {
			m.Update(huh.NextField())
		}
		m.Update(tea.PasteMsg{Content: value})
	}
}

func registrationRequest(t *testing.T, m *model) tea.Cmd {
	t.Helper()
	s := m.active.(*registerScreen)
	for cmd := press(m, tea.KeyEnter); cmd != nil; {
		_, next := m.Update(cmd())
		if s.form == nil {
			if next == nil || !strings.Contains(m.View().Content, "Creating account…") {
				t.Fatal("expected a pending registration request")
			}
			return next
		}
		cmd = next
	}
	t.Fatal("Enter did not submit the confirmed credentials")
	return nil
}
