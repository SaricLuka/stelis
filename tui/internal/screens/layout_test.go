package screens

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func resizeScreen(m *model, width, height int) {
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
}

func checkScreenDimensions(t *testing.T, view tea.View, width, height int) []string {
	t.Helper()
	lines := strings.Split(view.Content, "\n")
	if !view.AltScreen || len(lines) != height {
		t.Fatalf("view has %d rows, want %d in full-screen mode", len(lines), height)
	}
	for i, line := range lines {
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("row %d is %d columns wide, want at most %d", i+1, got, width)
		}
	}
	return lines
}

func TestMainMenuUsesTerminalHeight(t *testing.T) {
	m := newTestModel(t)
	for _, size := range []tea.WindowSizeMsg{
		{Width: 80, Height: 32},
		{Width: 80, Height: 4},
		{Width: 32, Height: 12},
	} {
		m.Update(size)
		view := m.View()
		rows := checkScreenDimensions(t, view, size.Width, size.Height)
		labels := []string{"Login", "Check health", "Settings"}
		if size.Height > 4 {
			labels = append(labels, "Register")
		}
		for _, label := range labels {
			if !strings.Contains(view.Content, label) {
				t.Fatalf("%q missing from %dx%d menu", label, size.Width, size.Height)
			}
		}
		if !strings.Contains(rows[len(rows)-1], "Commands: Ctrl+X") {
			t.Fatalf("shortcuts should end on the bottom row: %q", rows[len(rows)-1])
		}
		if !strings.Contains(ansi.Strip(view.Content), "1/4 │") {
			t.Fatal("expected the main menu's list position")
		}
	}

	resizeScreen(m, 80, 3)
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	content := m.View().Content
	if !strings.Contains(content, theme.FlowerPrompt+"Settings") || !strings.Contains(ansi.Strip(content), "3/4 │") {
		t.Fatal("the selected item and position should stay visible when the menu spans more than one page")
	}
	press(m, tea.KeyEnter)
	if _, ok := m.active.(*settingsScreen); !ok {
		t.Fatal("Settings should be selectable in a three-row terminal")
	}
	press(m, tea.KeyEsc)
	resizeScreen(m, 80, 24)
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"Settings") {
		t.Fatal("returning and resizing should keep the selected menu item")
	}
}

func TestChatsUsesRemainingRows(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.active.(*mainMenu), config.Session{Token: "test-token"})
	m.active = chats
	var saved contracts.Chats
	for i := range 12 {
		saved = append(saved, models.Chat{ID: int64(i + 1), Title: fmt.Sprintf("Saved chat %02d", i+1)})
	}
	m.Update(chatsResult{screen: chats, chats: saved})
	chats.items.Select(11)
	resizeScreen(m, 80, 8)
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"Saved chat 11") {
		t.Fatal("the selected chat should stay visible after shrinking the terminal")
	}
	before := chats.items.Height()
	chats.status = "A chat status message"
	resizeScreen(m, 80, 8)
	view := m.View()
	if chats.items.Height() != before-1 || !strings.Contains(view.Content, chats.status) ||
		!strings.Contains(view.Content, theme.FlowerPrompt+"Saved chat 11") {
		t.Fatal("the status should use one content row and preserve the selected chat")
	}
	rows := checkScreenDimensions(t, view, 80, 8)
	if !strings.Contains(rows[7], "Commands: Ctrl+X") {
		t.Fatalf("Chats shortcuts should reach the bottom row: %q", rows)
	}
	if !strings.Contains(ansi.Strip(view.Content), "12/13 │") {
		t.Fatal("expected the Chats list position after resizing")
	}
}

func TestLoginFocusSurvivesResize(t *testing.T) {
	m := newTestModel(t)
	press(m, tea.KeyEnter)
	login := m.active.(*loginScreen)
	m.Update(loginHealthChecked{screen: login})
	typeText(m, "alex")
	m.Update(huh.NextField())

	resizeScreen(m, 80, 5)
	view := m.View()
	rows := checkScreenDimensions(t, view, 80, 5)
	if !strings.Contains(view.Content, "Password") || !strings.Contains(view.Content, theme.FlowerPrompt) ||
		!strings.Contains(view.Content, "Submit: enter") || !strings.Contains(rows[4], "Commands: Ctrl+X") {
		t.Fatal("the focused field and destination row for shortcuts should survive a resize")
	}
	resizeScreen(m, 80, 22)
	if !strings.Contains(m.View().Content, "alex") || !strings.Contains(m.View().Content, "Password") {
		t.Fatal("resizing should preserve credentials already entered")
	}
}

func TestLogoutAnswerSurvivesResize(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.active.(*mainMenu), config.Session{Token: "test-token"})
	m.active = chats
	press(m, tea.KeyEsc)
	press(m, tea.KeyRight)

	for _, size := range []tea.WindowSizeMsg{{Width: 30, Height: 3}, {Width: 80, Height: 24}} {
		m.Update(size)
		view := m.View()
		checkScreenDimensions(t, view, size.Width, size.Height)
		if !strings.Contains(view.Content, "Yes") || !strings.Contains(view.Content, "No") {
			t.Fatal("resizing should keep both logout choices visible")
		}
	}

	// Huh saves the chosen answer before emitting the form completion message.
	m.Update(huh.NextField())
	if !chats.confirm.GetBool(logoutField) {
		t.Fatal("resizing should preserve the selected logout answer")
	}
}

func TestCommandFooterTracksTerminalHeight(t *testing.T) {
	m := newTestModel(t)
	openCommands(m, "help")
	for _, size := range []tea.WindowSizeMsg{
		{Width: 80, Height: 23},
		{Width: 46, Height: 12},
		{Width: 80, Height: 5},
	} {
		m.Update(size)
		view := m.View()
		rows := checkScreenDimensions(t, view, size.Width, size.Height)
		if !strings.Contains(rows[len(rows)-1], "Close: Esc") || !strings.Contains(view.Content, "/help") {
			t.Fatal("expected command suggestions and bottom shortcuts after resize")
		}
	}
	press(m, tea.KeyEsc)
	rows := checkScreenDimensions(t, m.View(), 80, 5)
	if !strings.Contains(rows[4], "Commands: Ctrl+X") || !strings.Contains(m.View().Content, "Settings") {
		t.Fatal("closing the command prompt should restore menu rows and bottom shortcuts")
	}
}
