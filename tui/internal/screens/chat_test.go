package screens

import (
	"encoding/json"
	"image/color"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func TestChatTranscriptFormat(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.menu, config.Session{Token: "session"})
	chat := newChatScreen(chats, models.Chat{ID: 56})
	chat.messages = contracts.Messages{
		{Role: "user", Content: "Hello\n"},
		{Role: "assistant", Content: "\nHi there.\nHow can I help?"},
	}
	chat.state = chatSending
	chat.draft = "A follow-up"
	m.active = chat
	chat.updateTranscript()
	resizeScreen(m, 80, 16)

	want := "    > user: Hello\n\n    > assistant: Hi there.\n    How can I help?\n\n    > user: A follow-up"
	if got := ansi.Strip(chat.content.transcript.GetContent()); got != want {
		t.Fatalf("transcript = %q, want %q", got, want)
	}

	checkRoleColors := func() {
		t.Helper()
		expected := map[string]color.Color{
			"> user:":      m.appearance.Accent().GetForeground(),
			"> assistant:": m.appearance.SecondaryAccent().GetForeground(),
		}
		for _, line := range uv.NewStyledString(m.View().Content).Lines(ansi.GraphemeWidth) {
			for label, foreground := range expected {
				if strings.HasPrefix(line.String(), "    "+label) {
					actual := line[4].Style.Fg
					if actual == nil || color.RGBAModel.Convert(actual) != color.RGBAModel.Convert(foreground) {
						t.Errorf("%s foreground = %v, want %v", label, actual, foreground)
					}
					delete(expected, label)
				}
			}
		}
		if len(expected) != 0 {
			t.Fatalf("role labels missing from the view: %v", expected)
		}
	}
	checkRoleColors()
	chooseTheme(m, config.HighContrastTheme)
	checkRoleColors()
}

func TestChatWrapsAtSpacesAfterResize(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.menu, config.Session{Token: "session"})
	chat := newChatScreen(chats, models.Chat{ID: 56})
	chat.messages = contracts.Messages{{Role: "user", Content: "Hello well-known world"}}
	m.active = chat
	chat.updateTranscript()

	resizeScreen(m, 28, 12)
	if got := ansi.Strip(chat.content.transcript.GetContent()); got != "    > user: Hello\n    well-known world" {
		t.Fatalf("narrow transcript should wrap inside both margins: %q", got)
	}
	resizeScreen(m, 40, 12)
	if got := ansi.Strip(chat.content.transcript.GetContent()); got != "    > user: Hello well-known world" {
		t.Fatalf("wider transcript did not reflow: %q", got)
	}
}

func TestChatScrollsLongReplyWithComposerOpen(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.menu, config.Session{Token: "session"})
	chat := newChatScreen(chats, models.Chat{ID: 56})
	chat.messages = contracts.Messages{{
		Role:    "assistant",
		Content: "First sentence. " + strings.Repeat("More words from the reply. ", 38) + "\nLast sentence.",
	}}
	chat.draft = "Unsent draft"
	chat.newComposer()
	chat.updateTranscript()
	m.active = chat
	resizeScreen(m, 56, 12)

	transcript := &chat.content.transcript
	if view := m.View(); view.MouseMode != tea.MouseModeCellMotion || !transcript.AtBottom() ||
		!strings.Contains(view.Content, "Last sentence.") {
		t.Fatalf("expected mouse reporting and the end of the reply on open (mode %v, bottom %t):\n%s", view.MouseMode, transcript.AtBottom(), ansi.Strip(view.Content))
	}
	bottom := transcript.YOffset()
	press(m, tea.KeyUp)
	if transcript.YOffset() != bottom-1 {
		t.Fatal("Up should scroll by one line")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if transcript.YOffset() >= bottom-1 {
		t.Fatal("the mouse wheel should scroll up")
	}
	press(m, tea.KeyPgUp)
	if transcript.YOffset() >= bottom-1-transcript.MouseWheelDelta {
		t.Fatal("PgUp should scroll toward the beginning of the reply")
	}
	for range transcript.TotalLineCount() {
		if transcript.AtTop() {
			break
		}
		press(m, tea.KeyPgUp)
	}
	if view := m.View().Content; !strings.Contains(view, "First sentence.") ||
		!strings.Contains(view, "Unsent draft") {
		t.Fatal("the beginning of the reply and the draft should be visible together")
	}
	press(m, tea.KeyDown)
	if transcript.YOffset() != 1 {
		t.Fatal("Down should scroll by one line")
	}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if transcript.YOffset() <= 1 {
		t.Fatal("the mouse wheel should scroll down")
	}
	beforePageDown := transcript.YOffset()
	press(m, tea.KeyPgDown)
	if transcript.YOffset() <= beforePageDown {
		t.Fatal("PgDn should scroll toward the end of the reply")
	}
	resizeScreen(m, 180, 12)
	if transcript.PastBottom() {
		t.Fatal("a wider terminal should clamp the scroll position after rewrapping")
	}

	openCommands(m)
	offset := transcript.YOffset()
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if m.View().MouseMode != tea.MouseModeNone || transcript.YOffset() != offset {
		t.Fatal("opening commands should suspend chat wheel input")
	}
}

func TestChatSendValidationFeedback(t *testing.T) {
	for _, test := range []struct {
		name, body, want string
		status           int
	}{
		{"unavailable model", `{"type":"` + contracts.ModelUnavailableProblem + `","detail":"Model unavailable."}`, "The selected model is no longer available. Press Ctrl+X and open /model to choose another.", 422},
		{"validation errors", `{"detail":"Validation failed","errors":[{"message":"Message cannot be blank.","value":"private value"},{"message":"Model must be valid."}]}`, "Message cannot be blank. Model must be valid.", 422},
		{"provider failure", `{"detail":"AI provider request failed.\u001b\nCheck the connection."}`, "AI provider request failed. Check the connection.", 502},
		{"non-JSON response", "private value", "the server returned HTTP 502 (Bad Gateway)", 502},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/chats/56/messages" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/problem+json")
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			m := newTestModel(t)
			m.menu.client = backend.NewClient(server.URL)
			chats := newChatsScreen(m.menu, config.Session{Token: "session"})
			chat := newChatScreen(chats, models.Chat{ID: 56, ConnectionID: 12, Model: "example"})
			chat.draft = "Hello"
			m.active = chat
			dispatchCommand(m, chat.send())
			if chat.status != test.want || chat.draft != "Hello" || chat.state != chatComposing {
				t.Fatalf("unexpected chat state after rejection: status=%q draft=%q state=%v", chat.status, chat.draft, chat.state)
			}
			if view := m.View().Content; strings.Contains(view, "private value") ||
				!strings.Contains(view, "Hello") {
				t.Fatal("expected to see the draft without raw error details")
			}
		})
	}
}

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
		case "GET /chats/connections/22/models":
			w.WriteHeader(http.StatusBadGateway)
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
			if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
				t.Error(err)
			}
			if message.Content == "First" && message.Target == nil {
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`[{"id":1,"role":"assistant","content":"First reply"}]`))
				return
			}
			if message.Content != "Hello" || message.Target == nil || *message.Target != want {
				t.Errorf("unexpected message with override: %+v", message)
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
		!strings.Contains(m.View().Content, "/default-chat") {
		t.Fatal("starting before defaults are set should show the default chat command and stay on Chats")
	}

	run := func(text string) tea.Cmd {
		t.Helper()
		openCommands(m, text)
		return m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	pick := func(text, filter string) {
		t.Helper()
		load := run(text)
		if load == nil {
			t.Fatalf("%s did not load choices", text)
		}
		m.Update(load())
		if filter != "" {
			m.Update(tea.PasteMsg{Content: filter})
		}
		press(m, tea.KeyEnter)
	}
	loadProviders := run("default-chat")
	if loadProviders == nil {
		t.Fatal("default-chat should be available while chats are loading")
	}
	prompt := m.prompt
	m.Update(loadChats())
	if m.prompt != prompt || m.active != chats || chats.state != chatsReady {
		t.Fatal("loading the chat list should preserve the picker and finish loading")
	}
	m.Update(loadProviders())
	if !strings.Contains(m.View().Content, "Default chat (1/2)") {
		t.Fatal("expected the connection step")
	}
	dispatchCommand(m, press(m, tea.KeyEnter))
	if m.prompt != prompt || !strings.Contains(m.View().Content, "Default chat (2/2) · Choose model for Personal") || chats.preferences().Default != (contracts.ChatTarget{}) {
		t.Fatal("choosing a connection should advance to the model step without saving")
	}
	press(m, tea.KeyEnter)
	if _, footer, _ := strings.Cut(m.View().Content, "Commands: Ctrl+X"); !strings.Contains(footer, "Default: Personal · model default-model") {
		t.Fatal("expected the default connection name and model after the footer shortcuts")
	}
	previous := chats.preferences().Default
	loadProviders = run("default-chat")
	m.Update(loadProviders())
	typeText(m, "Work")
	dispatchCommand(m, press(m, tea.KeyEnter))
	if !strings.Contains(m.View().Content, "Enter model ID…") {
		t.Fatal("manual default model entry should remain available if listing fails")
	}
	press(m, tea.KeyEnter)
	press(m, tea.KeyEsc)
	if m.prompt == nil || !strings.Contains(m.View().Content, "/default-chat") || chats.preferences().Default != previous {
		t.Fatal("canceling should return to commands and preserve both previous defaults")
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyEnter)
	chat := m.active.(*chatScreen)
	if chat.chat.ID != 0 || chat.state != chatComposing || len(chats.items.Items()) != 1 {
		t.Fatal("opening a draft should not create a chat")
	}
	press(m, tea.KeyEnter)
	if chat.state != chatComposing || !strings.Contains(m.View().Content, "Message must be nonblank") {
		t.Fatal("blank submission should stay in the draft")
	}
	pick("provider", "PROVIDER B")
	if chat.target().ConnectionID != 22 || chats.preferences().Default.ConnectionID != 11 {
		t.Fatal("draft choice changed the defaults")
	}
	press(m, tea.KeyEsc)
	if m.active != chats || len(chats.items.Items()) != 1 {
		t.Fatal("leaving the draft should discard it")
	}
	press(m, tea.KeyEnter)
	chat = m.active.(*chatScreen)
	send := func(text string) {
		m.Update(tea.PasteMsg{Content: text})
		for cmd := m.route(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil; {
			if chat.state == chatSending {
				dispatchCommand(m, cmd)
				break
			}
			cmd = m.route(cmd())
		}
	}
	send("First")
	if chat.chat.ID != 7 || len(chats.items.Items()) != 2 || !strings.Contains(m.View().Content, "First reply") {
		t.Fatal("first send should create a chat and show the reply")
	}

	pick("provider", "PROVIDER B")
	if got := chat.target(); got.ConnectionID != 22 || got.Model != "" {
		t.Fatalf("switching provider should clear the old model: %+v", got)
	}
	loadModels := run("model")
	m.Update(loadModels())
	if !strings.Contains(m.View().Content, "Enter model ID…") {
		t.Fatal("manual model entry should be available when listing models fails")
	}
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "Enter model ID") {
		t.Fatal("manual model entry should open a form")
	}
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "Model must contain") {
		t.Fatal("the model form should validate the ID")
	}
	m.Update(tea.PasteMsg{Content: "other/model"})
	dispatchCommand(m, press(m, tea.KeyEnter))
	if m.prompt != nil || chat.draft != "" {
		t.Fatal("model form submission should close the prompt and leave the chat draft alone")
	}
	if _, footer, _ := strings.Cut(m.View().Content, "Commands: Ctrl+X"); !strings.Contains(footer, "Work · model other/model") {
		t.Fatal("expected the current connection name and model after the footer shortcuts")
	}
	send("Hello")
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
	load := m.route(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(load())
	reopened := m.active.(*chatScreen)
	if reopened == chat || reopened.target() != preferences.Chats[7] || !strings.Contains(m.View().Content, "Saved message") {
		t.Fatal("reopening should apply saved selections to a fresh screen")
	}

	press(m, tea.KeyEsc)
	loadProviders = run("default-chat")
	m.Update(loadProviders())
	typeText(m, "Work")
	dispatchCommand(m, press(m, tea.KeyEnter))
	press(m, tea.KeyEnter)
	m.Update(tea.PasteMsg{Content: "manual-model"})
	dispatchCommand(m, press(m, tea.KeyEnter))
	updated, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	account := updated.Accounts["alex"]
	if account.Default != (contracts.ChatTarget{ConnectionID: 22, Model: "manual-model"}) || account.Chats[7] != preferences.Chats[7] {
		t.Fatal("manual entry should save both defaults and preserve chat overrides")
	}
}

func TestReplySpinner(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.menu, config.Session{Token: "session"})
	chat := newChatScreen(chats, models.Chat{ID: 1, ConnectionID: 2, Model: "model"})
	m.active = chat
	chat.draft = "Hello"
	chat.send()
	first := chat.replySpinner.View()
	if !strings.Contains(ansi.Strip(m.View().Content), first+" 0s") {
		t.Fatal("missing initial spinner")
	}
	tick := spinner.TickMsg{ID: chat.replySpinner.ID(), Time: chat.sentAt.Add(62*time.Second + 300*time.Millisecond)}
	_, cmd := chat.Update(tick)
	if cmd == nil || first == chat.replySpinner.View() || !strings.Contains(ansi.Strip(m.View().Content), chat.replySpinner.View()+" 1m2s") {
		t.Fatal("expected spinner and elapsed time to advance")
	}
	chat.Update(chatMessageSent{screen: chat})
	if _, cmd := chat.Update(tick); cmd != nil || chat.status != "" {
		t.Fatal("spinner continued after completion")
	}
	chat.draft = "Another"
	chat.send()
	if _, cmd := chat.Update(tick); cmd != nil || chat.status != first+" 0s" {
		t.Fatal("previous tick affected new request")
	}
}

func TestFirstMessageRetryReusesChat(t *testing.T) {
	requests := make(chan string, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.URL.Path
		switch len(requests) {
		case 1, 3:
			w.WriteHeader(http.StatusBadGateway)
		case 2:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`[{"id":42,"connectionId":11,"model":"example"}]`))
		default:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`[{"id":1,"role":"user","content":"Hello"},{"id":2,"role":"assistant","content":"Reply"}]`))
		}
	}))
	defer server.Close()
	m := newTestModel(t)
	m.menu.client = backend.NewClient(server.URL)
	chats := newChatsScreen(m.menu, config.Session{Token: "session"})
	chat := newChatScreen(chats, models.Chat{ConnectionID: 11, Model: "example"})
	m.active = chat
	chat.draft = "Hello"
	dispatchCommand(m, chat.send())
	if chat.chat.ID != 0 || chat.draft != "Hello" || len(chats.items.Items()) != 1 {
		t.Fatal("creation failure should keep an unsaved draft")
	}
	dispatchCommand(m, chat.send())
	if chat.chat.ID != 42 || chat.draft != "Hello" || len(chats.items.Items()) != 2 {
		t.Fatal("message failure should retain the created chat and input")
	}
	dispatchCommand(m, chat.send())
	if chat.draft != "" || len(chat.messages) != 2 || len(chats.items.Items()) != 2 {
		t.Fatal("retry should complete the original chat")
	}
	checkRequests(t, requests, "POST /chats", "POST /chats", "POST /chats/42/messages", "POST /chats/42/messages")
}
