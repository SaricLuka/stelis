package screens

import (
	"context"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/command/builtin"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/config"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type screen interface {
	Init() tea.Cmd
	Update(tea.Msg) (screen, tea.Cmd)
	View() components.ScreenView
	commandScreen() command.Screen
}

type appearanceChanged struct{}

type screenCommands interface {
	commands() (command.Catalog, command.AdminLoader)
}

// model routes input to the active screen and handles terminal-wide events.
type model struct {
	ctx        context.Context
	menu       *mainMenu
	active     screen
	size       tea.WindowSizeMsg
	appearance *theme.Appearance
	prompt     *command.Prompt
	commands   command.Catalog
}

// New opens the saved session's chat list or the main menu.
func New(ctx context.Context, settings config.Config, save func(config.Config) error) *model {
	appearance := &theme.Appearance{HighContrast: settings.Theme == config.HighContrastTheme}
	menu := newMainMenu(ctx, appearance, settings, save)
	setTheme := func(mode config.Theme) error {
		updated := menu.settings
		updated.Theme = mode
		if err := menu.saveSettings(updated); err != nil {
			return err
		}
		appearance.HighContrast = mode == config.HighContrastTheme
		return nil
	}
	setCompactFooter := func(compact bool) error {
		updated := menu.settings
		updated.CompactFooter = compact
		return menu.saveSettings(updated)
	}
	var active screen = menu
	if session := settings.Session; session != nil && session.Token != "" && session.Username != "" {
		active = newChatsScreen(menu, *session)
	}
	return &model{
		ctx:        ctx,
		menu:       menu,
		active:     active,
		size:       tea.WindowSizeMsg{Width: 80, Height: 24},
		appearance: appearance,
		commands:   builtin.Catalog(setTheme, setCompactFooter),
	}
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.active.Init(), m.layout().Resize())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && components.Quit.Matches(key) {
		m.closePrompt()
		return m, tea.Quit
	}
	cmd := m.route(msg)
	return m, tea.Batch(cmd, m.layout().Resize())
}

func (m *model) route(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = msg
		if m.prompt != nil {
			m.prompt.Resize(msg.Width)
		}
		return nil
	case tea.KeyPressMsg:
		if m.prompt != nil {
			return m.updatePrompt(msg)
		}
		if command.Open.Matches(msg) {
			var extra command.Catalog
			var load command.AdminLoader
			if local, ok := m.active.(screenCommands); ok {
				extra, load = local.commands()
			}
			m.prompt = command.NewPrompt(m.ctx, slices.Concat(m.commands, extra), m.active.commandScreen(), m.appearance, m.size.Width)
			return m.prompt.Init(load)
		}
	case tea.PasteMsg:
		if m.prompt != nil {
			return m.updatePrompt(msg)
		}
	case tea.MouseWheelMsg:
		if m.prompt != nil {
			return nil
		}
	case command.Message:
		if m.prompt != nil {
			return m.updatePrompt(msg)
		}
		return nil
	}

	return m.updateActive(msg)
}

func (m *model) updatePrompt(msg tea.Msg) tea.Cmd {
	appearance := *m.appearance
	closePrompt, cmd := m.prompt.Update(msg)
	if closePrompt {
		result := m.prompt.Result()
		m.closePrompt()
		// Apply completed writes before the next key can change the active screen.
		if result != nil {
			return m.updateActive(result)
		}
	}
	if *m.appearance != appearance {
		// Huh rebuilds its cached group view on Update, even at the same size.
		return tea.Batch(cmd, m.updateActive(appearanceChanged{}))
	}
	return cmd
}

func (m *model) closePrompt() {
	if m.prompt != nil {
		m.prompt.Close()
		m.prompt = nil
	}
}

func (m *model) updateActive(msg tea.Msg) tea.Cmd {
	scope := m.active.commandScreen()
	next, cmd := m.active.Update(msg)
	if next != m.active {
		m.closePrompt()
		m.active = next
		return tea.Batch(cmd, m.active.Init())
	}
	if m.prompt == nil {
		return cmd
	}
	if m.active.commandScreen() != scope {
		// Opening or closing a confirmation can change scope within the same screen.
		m.closePrompt()
		return cmd
	}
	// Background messages can update a screen while its keyboard input goes to the prompt.
	return tea.Batch(cmd, m.prompt.UpdateInput(msg))
}

func (m *model) layout() components.ScreenLayout {
	view := m.active.View()
	compactFooter := m.menu.settings.CompactFooter
	if m.prompt != nil {
		return m.prompt.Layout(view, m.size, compactFooter)
	}
	if compactFooter {
		view.Footer = nil
	} else {
		view.Footer = append(view.Footer, command.Open)
	}
	return view.Layout(*m.appearance, m.size, nil)
}

func (m *model) View() tea.View {
	view := m.layout().Render()
	if m.prompt == nil && m.active.commandScreen() == command.Chat {
		view.MouseMode = tea.MouseModeCellMotion
	}
	return view
}
