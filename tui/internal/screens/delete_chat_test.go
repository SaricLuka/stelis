package screens

import (
	"image/color"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func TestDeleteChatCommand(t *testing.T) {
	requests := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.Header.Get("Authorization") != "Bearer session" {
			t.Error("expected authenticated DELETE")
		}
		requests <- r.URL.Path
		if r.URL.Path == "/chats/5" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	m := newTestModel(t)
	m.menu.client = backend.NewClient(server.URL)
	chats := newChatsScreen(m.menu, config.Session{Username: "alex", Token: "session"})
	m.active = chats
	chats.onChatsLoaded(chatsResult{screen: chats, chats: contracts.Chats{{ID: 7, Title: "Same"}, {ID: 6, Title: "Keep"}, {ID: 5, Title: "Same"}, {ID: 4, Title: "Last"}}})
	for _, id := range []int64{0, 7, 6, 5, 4} {
		if err := chats.saveTarget(id, contracts.ChatTarget{ConnectionID: 1, Model: "model"}); err != nil {
			t.Fatal(err)
		}
	}
	enter := func() { dispatchCommand(m, press(m, tea.KeyEnter)) }

	openCommands(m, "chat")
	enter()
	expectText(t, m, "Manage chats")
	expectText(t, m, "Delete chat")
	enter()
	expectText(t, m, "#7 · Same")
	enter()
	expectText(t, m, "Select at least one chat")
	press(m, tea.KeyDown)
	press(m, tea.KeySpace)
	enter()
	expectText(t, m, "Delete chat #7?")
	enter()
	if len(requests) != 0 || m.prompt != nil {
		t.Fatal("cancel must not delete chats")
	}
	openCommands(m, "chat")
	enter()
	enter()
	press(m, tea.KeySpace)
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	press(m, tea.KeySpace)
	enter()
	expectText(t, m, "Delete 3 selected chats?")
	press(m, tea.KeyLeft)
	enter()
	checkRequests(t, requests, "/chats/7", "/chats/5", "/chats/4")
	expectText(t, m, "Deleted 2 of 3 chats")
	items := chats.items.Items()
	if len(items) != 3 || items[0] != newChat || items[1].(savedChat).ID != 6 || items[2].(savedChat).ID != 5 {
		t.Fatal("expected failed and unselected chats to remain")
	}
	prefs := chats.preferences()
	if len(prefs.Chats) != 2 || prefs.Chats[6].Model != "model" || prefs.Chats[5].Model != "model" || prefs.Default.Model != "model" {
		t.Fatal("only deleted chat preferences should be removed")
	}
}

func TestDeleteChatAll(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.menu, config.Session{Username: "alex"})
	m.active = chats
	chats.onChatsLoaded(chatsResult{screen: chats, chats: contracts.Chats{{ID: 7}, {ID: 6}}})
	enter := func() { dispatchCommand(m, press(m, tea.KeyEnter)) }
	openCommands(m, "chat")
	enter()
	enter()
	checkAll := func(want color.Color) {
		t.Helper()
		for _, line := range uv.NewStyledString(m.View().Content).Lines(ansi.GraphemeWidth) {
			if strings.Contains(line.String(), "Chat #7") {
				t.Fatal("All must precede the chats")
			}
			if !strings.Contains(line.String(), "All") {
				continue
			}
			for _, cell := range line {
				if cell.Content != "A" {
					continue
				}
				fg := cell.Style.Fg
				if fg == nil || color.RGBAModel.Convert(fg) != color.RGBAModel.Convert(want) {
					t.Fatalf("All foreground = %v, want %v", fg, want)
				}
				return
			}
		}
		t.Fatal("missing All row")
	}
	selected := m.appearance.SecondaryAccent().GetForeground()
	checkAll(color.White)
	press(m, tea.KeySpace)
	checkAll(selected)
	press(m, tea.KeySpace)
	checkAll(color.White)
	enter()
	if !strings.Contains(m.View().Content, "Select at least one chat") {
		t.Fatal("second toggle should clear every chat")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeySpace)
	checkAll(color.White)
	press(m, tea.KeyDown)
	press(m, tea.KeySpace)
	checkAll(selected)
	enter()
	if !strings.Contains(m.View().Content, "Delete 2 selected chats?") {
		t.Fatal("All should not count as a chat")
	}
}
