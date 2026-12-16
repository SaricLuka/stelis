package screens

import (
	"errors"
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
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

func openCommands(m *model, text ...string) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
	for _, value := range text {
		typeText(m, value)
	}
	return cmd
}

// dispatchCommand delivers navigation and request results without running recurring timers.
func dispatchCommand(m *model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, child := range msg {
			dispatchCommand(m, child)
		}
	case command.Message, chatMessageSent:
		_, next := m.Update(msg)
		dispatchCommand(m, next)
	}
}

func expectText(t *testing.T, m *model, text string) {
	t.Helper()
	if !strings.Contains(ansi.Strip(m.View().Content), text) {
		t.Fatalf("missing %q in %s", text, ansi.Strip(m.View().Content))
	}
}

func checkRequests(t *testing.T, requests <-chan string, want ...string) {
	t.Helper()
	if len(requests) != len(want) {
		t.Fatalf("got %d requests, want %d", len(requests), len(want))
	}
	for _, expected := range want {
		if got := <-requests; got != expected {
			t.Fatalf("request = %q, want %q", got, expected)
		}
	}
}

func TestCommandKeysAndDropdowns(t *testing.T) {
	m := newTestModel(t)
	menu := m.active.(*mainMenu)
	press(m, tea.KeyDown)
	typeText(m, "/")
	press(m, tea.KeyF2)
	if m.prompt != nil {
		t.Fatal("only Ctrl+X should open commands")
	}
	openCommands(m)
	if content := m.View().Content; m.prompt == nil || !strings.Contains(content, theme.FlowerPrompt+"/footer") ||
		!strings.Contains(content, "/help") || !strings.Contains(content, "/theme") ||
		!strings.Contains(ansi.Strip(content), "1/3 │") {
		t.Fatal("expected all three command suggestions with the first highlighted")
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyTab)
	if content := m.View().Content; !strings.Contains(content, "Choose a help topic") ||
		!strings.Contains(content, "All commands") || !strings.Contains(content, "/footer") {
		t.Fatal("Tab should open the Help dropdown")
	}
	typeText(m, "HEMEz")
	press(m, tea.KeyEnter)
	if content := m.View().Content; !strings.Contains(content, "No matching choices.") ||
		strings.Contains(content, "All commands") || strings.Contains(content, "/theme") ||
		!strings.Contains(ansi.Strip(content), "0/0 │") {
		t.Fatal("expected an empty dropdown and no action when the filter has no matches")
	}
	press(m, tea.KeyBackspace)
	press(m, tea.KeyTab)
	if content := m.View().Content; !strings.Contains(ansi.Strip(content), "Filter: HEME") ||
		!strings.Contains(content, theme.FlowerPrompt+"/theme") || strings.Contains(content, "All commands") ||
		!strings.Contains(ansi.Strip(content), "1/1 │") {
		t.Fatal("editing the filter should restore the matching choice")
	}
	resizeScreen(m, 80, 3)
	if content := m.View().Content; !strings.Contains(ansi.Strip(content), "Filter: HEME") ||
		!strings.Contains(content, theme.FlowerPrompt+"/theme") {
		t.Fatal("the filter and highlighted choice should remain visible after resizing")
	}
	resizeScreen(m, 80, 24)
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "Choose and save the TUI theme.") {
		t.Fatal("expected help for the selected topic")
	}
	press(m, tea.KeyEsc)
	if m.prompt == nil || !strings.Contains(m.View().Content, "/help") || !strings.Contains(m.View().Content, "Close: Esc") {
		t.Fatal("Esc from a help topic should return to the command picker")
	}
	press(m, tea.KeyEsc)
	if m.prompt != nil || m.active != menu || menu.items.SelectedItem() != health {
		t.Fatal("closing the prompt should preserve the screen and its selection")
	}
}

func TestCommandsUseOriginScreen(t *testing.T) {
	m := newTestModel(t)
	ran := false
	m.commands = append(m.commands, command.Command{
		Name:        "example",
		Description: "Run an action on this screen.",
		Screens:     []command.Screen{command.Login},
		Open: func(command.Catalog) command.Output {
			ran = true
			return command.Output{}
		},
	})

	press(m, tea.KeyEnter)
	origin := m.active
	openCommands(m, "Ex")
	if !strings.Contains(m.View().Content, theme.FlowerPrompt+"/example") {
		t.Fatal("the current screen's command should appear in suggestions")
	}
	press(m, tea.KeyEnter)
	if !ran || m.prompt != nil || m.active != origin {
		t.Fatal("the current screen should handle its command")
	}

	press(m, tea.KeyEsc)
	openCommands(m, "help")
	press(m, tea.KeyEnter)
	if strings.Contains(m.View().Content, "/example") {
		t.Fatal("help should exclude commands scoped to another screen")
	}
	press(m, tea.KeyEsc)
	typeText(m, "example")
	press(m, tea.KeyEnter)
	if m.prompt == nil || !strings.Contains(m.View().Content, "No matching commands") {
		t.Fatal("command search should exclude commands scoped to another screen")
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
		m.commands = append(m.commands, command.Command{Name: name, Open: func(command.Catalog) command.Output { return command.Output{} }})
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
		!strings.Contains(content, "/footer") || !strings.Contains(content, "/help") ||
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
	if m.prompt != nil {
		t.Fatal("Tab should run the selected command")
	}
}

func chooseTheme(m *model, mode config.Theme) {
	openCommands(m, "theme")
	press(m, tea.KeyEnter)
	if mode == config.StelisTheme {
		press(m, tea.KeyDown)
	}
	press(m, tea.KeyEnter)
}

func TestCommandTheme(t *testing.T) {
	m := newTestModel(t)
	checkColors := func(mode config.Theme) {
		t.Helper()
		view := m.View()
		if view.BackgroundColor != nil || view.ForegroundColor != nil {
			t.Fatal("the theme should leave the terminal's default colors alone")
		}
		lines := uv.NewStyledString(view.Content).Lines(ansi.GraphemeWidth)
		checkScreenDimensions(t, view, m.size.Width, m.size.Height)
		for y, line := range lines {
			for x, cell := range line {
				if cell.Style.Fg == nil {
					t.Fatalf("cell (%d, %d) has no foreground", x, y)
				}
				if mode == config.StelisTheme && cell.Style.Bg != nil {
					t.Fatalf("cell (%d, %d) overrides the terminal background", x, y)
				}
				if mode == config.HighContrastTheme && cell.Style.Bg == nil {
					t.Fatalf("cell (%d, %d) has no high-contrast background", x, y)
				}
			}
			if mode == config.HighContrastTheme && (len(line) == 0 ||
				color.Gray16Model.Convert(line[len(line)-1].Style.Bg) != color.Black) {
				t.Fatalf("right edge of row %d does not use the theme background", y)
			}
		}
	}
	checkColors(config.StelisTheme)
	defaultView := m.View().Content
	openCommands(m, "TH")
	press(m, tea.KeyEnter)
	checkColors(config.StelisTheme)
	if content := m.View().Content; !strings.Contains(content, "Choose a theme") ||
		!strings.Contains(content, theme.FlowerPrompt+"high-contrast") || !strings.Contains(content, "stelis") {
		t.Fatal("expected the theme dropdown after selecting /theme")
	}
	press(m, tea.KeyEnter)
	checkColors(config.HighContrastTheme)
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
	openCommands(m, "theme")
	press(m, tea.KeyEnter)
	press(m, tea.KeyDown)
	resizeScreen(m, 46, 12)
	checkColors(config.HighContrastTheme)
	press(m, tea.KeyEnter)
	checkColors(config.StelisTheme)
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
	chooseTheme(m, config.HighContrastTheme)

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
		chooseTheme(m, want)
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
	m := New(t.Context(), config.Config{Theme: config.HighContrastTheme}, func(config.Config) error {
		return errors.New("read-only directory")
	})
	chooseTheme(m, config.StelisTheme)
	content := m.View().Content
	if !m.appearance.HighContrast || m.prompt == nil ||
		!strings.Contains(content, "Unable to save the theme") || !strings.Contains(content, theme.FlowerPrompt+"stelis") {
		t.Fatal("expected a visible save error, the original appearance, and the same highlighted choice")
	}
}

func TestCommandFooterSwitchesAndPersists(t *testing.T) {
	file := config.File(filepath.Join(t.TempDir(), "tui.json"))
	settings, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	m := New(t.Context(), settings, file.Save)
	if !strings.Contains(m.View().Content, "Move:") {
		t.Fatal("expected movement hints by default")
	}

	openCommands(m, "footer")
	press(m, tea.KeyEnter)
	if content := m.View().Content; !strings.Contains(content, theme.FlowerPrompt+"Compact") ||
		!strings.Contains(content, "Full") {
		t.Fatal("expected both footer styles")
	}
	press(m, tea.KeyEnter)
	rows := checkScreenDimensions(t, m.View(), m.size.Width, m.size.Height)
	if bottom := strings.TrimSpace(ansi.Strip(rows[len(rows)-1])); m.prompt != nil || bottom != "1/4" {
		t.Fatalf("compact main menu footer = %q, want only the list position", bottom)
	}

	stored, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	m = New(t.Context(), stored, file.Save)
	if strings.Contains(m.View().Content, "Commands:") {
		t.Fatal("the compact footer should survive restarting the TUI")
	}

	press(m, tea.KeyUp)
	if m.menu.items.SelectedItem() != register {
		t.Fatal("the movement key should still navigate in compact mode")
	}
	press(m, tea.KeyEnter)
	if content := m.View().Content; strings.Contains(content, "Submit:") || strings.Contains(content, "Quit:") {
		t.Fatal("compact forms should hide footer shortcuts")
	}

	openCommands(m, "footer")
	press(m, tea.KeyEnter)
	rows = checkScreenDimensions(t, m.View(), m.size.Width, m.size.Height)
	if bottom := strings.TrimSpace(ansi.Strip(rows[len(rows)-1])); bottom != "1/2" {
		t.Fatalf("compact command picker footer = %q, want only the list position", bottom)
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if content := m.View().Content; m.prompt != nil || !strings.Contains(content, "Next:") ||
		!strings.Contains(content, "Previous:") {
		t.Fatal("full mode should restore form navigation hints")
	}
	press(m, tea.KeyEsc)
	if content := m.View().Content; !strings.Contains(content, "Move:") || !strings.Contains(content, "Commands: Ctrl+X") {
		t.Fatal("full mode should restore movement and action shortcuts")
	}
}

func TestCtrlXClosesCommandPrompt(t *testing.T) {
	m := newTestModel(t)
	menu := m.active
	toggle := tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl}
	m.Update(toggle)
	m.Update(toggle)
	if m.prompt != nil || m.active != menu {
		t.Fatal("Ctrl+X should close the picker")
	}

	openCommands(m, "theme")
	press(m, tea.KeyEnter)
	m.Update(toggle)
	if m.prompt != nil || m.active != menu {
		t.Fatal("Ctrl+X should close a submenu")
	}
}
