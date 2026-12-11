package screens

import (
	"errors"
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func typeText(m *model, text string) {
	for _, r := range text {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func openCommands(m *model, text ...string) {
	m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	for _, value := range text {
		typeText(m, value)
	}
}

func TestCommandKeysAndCompletion(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	press(m, tea.KeyDown)
	typeText(m, "/")
	press(m, tea.KeyF2)
	if m.prompt != nil {
		t.Fatal("only Ctrl+X should open commands")
	}
	openCommands(m)
	if m.prompt == nil || !strings.Contains(m.View().Content, theme.FlowerPrompt+"/help") ||
		!strings.Contains(m.View().Content, "/theme") {
		t.Fatal("expected both command suggestions with the first highlighted")
	}
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "help " {
		t.Fatalf("Tab completed %q, want the first command", got)
	}
	if content := m.View().Content; !strings.Contains(content, theme.FlowerPrompt+"help") ||
		!strings.Contains(content, theme.PromptIndent+"theme") {
		t.Fatal("expected both help topics after the space")
	}
	typeText(m, "th")
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "help theme" {
		t.Fatalf("Tab completed %q, want the first matching help topic", got)
	}
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "/theme <stelis|high-contrast>") {
		t.Fatal("expected help for the completed topic")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEsc)
	if m.prompt != nil || m.active != menu || menu.items.SelectedItem() != health {
		t.Fatal("closing the prompt should preserve the screen and its selection")
	}

	openCommands(m, "theme ")
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "theme high-contrast" {
		t.Fatalf("Tab completed %q, want the first theme value", got)
	}

	press(m, tea.KeyEsc)
	openCommands(m, "th high-contrast")
	press(m, tea.KeyHome)
	press(m, tea.KeyRight)
	press(m, tea.KeyRight)
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "theme high-contrast" {
		t.Fatalf("editing the command name gave %q, want the argument preserved", got)
	}
}

func TestCommandsUseOriginScreen(t *testing.T) {
	m := newTestModel(t)
	menu := m.active
	press(m, tea.KeyEnter)
	origin := m.active
	var argument string
	m.commands = append(m.commands, command.Command{
		Name:        "echo",
		Usage:       "/echo <word>",
		Description: "Record one word on this screen.",
		Screens:     []command.Screen{command.Login},
		Run: func(args []string, _ command.Catalog) command.Output {
			if len(args) != 1 {
				return command.Error("Usage: /echo <word>")
			}
			argument = args[0]
			return command.Output{}
		},
	})

	openCommands(m)
	if !strings.Contains(m.View().Content, "/echo") {
		t.Fatal("the current screen's command should appear in suggestions")
	}
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "echo" {
		t.Fatalf("first suggestion was %q, want the screen command", got)
	}
	press(m, tea.KeyEsc)
	openCommands(m, "help")
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "/echo <word>") {
		t.Fatal("screen command missing from help")
	}
	press(m, tea.KeyEsc)
	openCommands(m, "EcHo one")
	press(m, tea.KeyEnter)
	if argument != "one" || m.prompt != nil || m.active != origin {
		t.Fatal("the current screen should handle its command with the supplied argument")
	}

	press(m, tea.KeyEsc)
	if m.active != menu {
		t.Fatal("Esc should return to the menu")
	}
	openCommands(m)
	if m.prompt == nil || strings.Contains(m.View().Content, "/echo") {
		t.Fatal("Ctrl+X should open commands without including another screen's command")
	}
	press(m, tea.KeyEsc)
	openCommands(m, "help echo")
	press(m, tea.KeyEnter)
	if m.prompt == nil || !strings.Contains(m.View().Content, "Unknown help topic") {
		t.Fatal("help should exclude commands scoped to another screen")
	}
	press(m, tea.KeyEsc)
	openCommands(m, "echo two")
	press(m, tea.KeyEnter)
	if m.prompt == nil || !strings.Contains(m.View().Content, "Unknown command") || argument != "one" {
		t.Fatal("screen-local command ran outside its origin")
	}
}

func TestCommandsLeaveFormsAndScreenUpdatesIntact(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	press(m, tea.KeyEnter)
	login := m.active.(*loginScreen)
	openCommands(m)
	if m.prompt == nil {
		t.Fatal("Ctrl+X should open commands while Login checks server health")
	}
	m.Update(loginHealthChecked{screen: login})
	press(m, tea.KeyEsc)
	typeText(m, "alex")
	m.Update(huh.NextField())
	typeText(m, "Good/")
	openCommands(m)
	if m.prompt == nil {
		t.Fatal("Ctrl+X should open commands from the password field")
	}
	typeText(m, "help")
	press(m, tea.KeyEsc)
	typeText(m, "Password1!")
	form := login.form
	m.Update(huh.NextField())
	if m.prompt != nil || form.GetString(passwordField) != "Good/Password1!" {
		t.Fatal("the login form should receive the password verbatim")
	}

	m.active = newChatsScreen(menu, config.Session{Token: "test-token"})
	chats := m.active.(*chatsScreen)
	press(m, tea.KeyEsc)
	press(m, tea.KeyRight)
	openCommands(m)
	if m.prompt == nil || chats.confirm == nil {
		t.Fatal("Ctrl+X should open commands over the logout confirmation")
	}
	press(m, tea.KeyEsc)
	m.Update(huh.NextField())
	if !chats.confirm.GetBool(logoutField) {
		t.Fatal("closing the command prompt should preserve the selected logout answer")
	}
	press(m, tea.KeyEsc)
	openCommands(m, "help")
	m.Update(chatsResult{screen: chats, err: backend.ErrUnauthorized})
	if m.prompt != nil || m.active == chats || !strings.Contains(m.View().Content, "Sign in again.") {
		t.Fatal("the session transition should dismiss the originating prompt")
	}
}

func TestCommandPanelLayout(t *testing.T) {
	m := newTestModel(t)
	for _, name := range []string{"aa", "bb", "cc", "dd"} {
		m.commands = append(m.commands, command.Command{Name: name})
	}
	openCommands(m)
	for _, width := range []int{80, 46, 10} {
		resizeScreen(m, width, 20)
		view := m.View()
		rows := checkScreenDimensions(t, view, width, 20)
		input := -1
		for i, row := range rows {
			if strings.TrimSpace(ansi.Strip(row)) == "/" {
				input = i
				break
			}
		}
		if input < 0 || input+3 >= len(rows) {
			t.Fatalf("command input has no room for suggestions at width %d", width)
		}
		for i, name := range []string{"/aa", "/bb", "/cc"} {
			if !strings.Contains(rows[input+1+i], name) {
				t.Fatalf("expected %s on row %d at width %d", name, input+1+i, width)
			}
		}
		if strings.Contains(view.Content, "/dd") {
			t.Fatalf("fourth suggestion visible at width %d", width)
		}
	}

	resizeScreen(m, 80, 20)
	for range 3 {
		press(m, tea.KeyDown)
	}
	if content := m.View().Content; !strings.Contains(content, theme.FlowerPrompt+"/dd") ||
		!strings.Contains(content, "/help") || !strings.Contains(content, "/theme") ||
		strings.Contains(content, "/cc") {
		t.Fatal("Down should scroll to the next three suggestions")
	}
	press(m, tea.KeyUp)
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"/cc") {
		t.Fatal("Up should scroll back to the previous suggestions")
	}
	resizeScreen(m, 80, 3)
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"/cc") {
		t.Fatal("resizing should keep the selected suggestion visible")
	}
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "cc" {
		t.Fatalf("Tab completed %q, want the selected suggestion", got)
	}
}

func TestCommandFooterShowsSuggestionPosition(t *testing.T) {
	m := newTestModel(t)
	assertFooter := func(first string) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		footer := view[strings.LastIndexByte(view, '\n')+1:]
		if !strings.HasPrefix(footer, first+" │ ") {
			t.Fatalf("footer starts with %q, want %q", footer, first)
		}
	}

	openCommands(m)
	assertFooter("1/2")
	press(m, tea.KeyDown)
	assertFooter("2/2")
	typeText(m, "h")
	assertFooter("1/1")
	typeText(m, "z")
	assertFooter("Move: ↑ or ↓")
	press(m, tea.KeyBackspace)
	typeText(m, "elp")
	press(m, tea.KeyEnter)
	assertFooter("Move: ↑ or ↓")
}

func TestCommandTheme(t *testing.T) {
	m := newTestModel(t)
	checkColors := func(background color.Color) {
		t.Helper()
		view := m.View()
		if view.BackgroundColor != nil || view.ForegroundColor != nil {
			t.Fatal("the theme should leave the terminal's default colors alone")
		}
		lines := uv.NewStyledString(view.Content).Lines(ansi.GraphemeWidth)
		checkScreenDimensions(t, view, m.size.Width, m.size.Height)
		for y, line := range lines {
			for x, cell := range line {
				if cell.Style.Bg == nil || cell.Style.Fg == nil {
					t.Fatalf("cell (%d, %d) has unset colors", x, y)
				}
			}
			// The right edge is empty even on the heading and shortcut rows.
			if len(line) == 0 || color.RGBAModel.Convert(line[len(line)-1].Style.Bg) != color.RGBAModel.Convert(background) {
				t.Fatalf("right edge of row %d does not use the theme background", y)
			}
		}
	}
	plum := lipgloss.Color("#140E18")
	checkColors(plum)
	defaultView := m.View().Content
	openCommands(m, "theme HI")
	checkColors(plum)
	press(m, tea.KeyTab)
	if got := m.prompt.Value(); got != "theme high-contrast" {
		t.Fatalf("case-insensitive completion gave %q", got)
	}
	press(m, tea.KeyEnter)
	checkColors(color.Black)
	content := m.View().Content
	selected := false
	for _, line := range uv.NewStyledString(content).Lines(ansi.GraphemeWidth) {
		if strings.HasPrefix(line.String(), theme.FlowerPrompt+"Login") {
			selected = color.Gray16Model.Convert(line[0].Style.Bg) == color.White &&
				color.Gray16Model.Convert(line[0].Style.Fg) == color.Black
		}
	}
	if !m.appearance.HighContrast || m.prompt != nil || !selected ||
		content == defaultView || newTestModel(t).appearance.HighContrast {
		t.Fatal("theme command should restyle the same screen and stay local to the TUI instance")
	}

	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if _, ok := m.active.(*settingsScreen); !ok || !m.appearance.HighContrast {
		t.Fatal("theme did not persist across navigation")
	}
	openCommands(m, "theme stelis")
	resizeScreen(m, 46, 12)
	checkColors(color.Black)
	press(m, tea.KeyEnter)
	checkColors(plum)
	if m.appearance.HighContrast || m.prompt != nil {
		t.Fatal("expected the default theme restored from Settings")
	}
}

func TestCommandThemeRefreshesConfirmationAtSameSize(t *testing.T) {
	m := newTestModel(t)
	chats := newChatsScreen(m.active.(*mainMenu), config.Session{Token: "test-token"})
	m.active = chats
	resizeScreen(m, 46, 3)
	press(m, tea.KeyEsc)
	openCommands(m, "theme high-contrast")
	press(m, tea.KeyEnter)

	for _, line := range uv.NewStyledString(m.View().Content).Lines(ansi.GraphemeWidth) {
		if !strings.Contains(line.String(), "No") {
			continue
		}
		for _, cell := range line {
			if cell.Style.Bg != nil && color.Gray16Model.Convert(cell.Style.Bg) == color.White {
				return
			}
		}
	}
	t.Fatalf("the selected logout choice should use the new high-contrast theme: %q, highContrast=%t", m.View().Content, m.appearance.HighContrast)
}

func TestCommandThemePersists(t *testing.T) {
	file := config.File(filepath.Join(t.TempDir(), "stelis", "tui.json"))
	settings, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != config.StelisTheme {
		t.Fatalf("the new config has theme %q", settings.Theme)
	}

	m := New(t.Context(), settings, file.Save)
	for _, want := range []config.Theme{config.HighContrastTheme, config.StelisTheme} {
		openCommands(m, "theme "+string(want))
		press(m, tea.KeyEnter)
		stored, err := file.LoadOrCreate()
		if err != nil {
			t.Fatal(err)
		}
		if stored.Theme != want {
			t.Fatalf("stored theme = %q, want %q", stored.Theme, want)
		}
		m = New(t.Context(), stored, file.Save)
		if m.appearance.HighContrast != (want == config.HighContrastTheme) {
			t.Fatalf("the new model did not apply %q", want)
		}
	}
}

func TestCommandThemeReportsSaveFailure(t *testing.T) {
	m := New(t.Context(), config.Config{Theme: config.StelisTheme}, func(config.Config) error {
		return errors.New("read-only directory")
	})
	openCommands(m, "theme high-contrast")
	press(m, tea.KeyEnter)
	if m.appearance.HighContrast || m.prompt == nil || !strings.Contains(m.View().Content, "Unable to save the theme") {
		t.Fatal("expected a visible save error and the original appearance")
	}
}
