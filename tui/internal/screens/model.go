package screens

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/tui/internal/components"
)

// model routes input to the active screen and handles terminal-wide events.
type model struct {
	active tea.Model
	size   tea.WindowSizeMsg
}

// New returns the terminal model with the main screen open.
func New(ctx context.Context) tea.Model {
	return &model{active: newMainMenu(ctx), size: tea.WindowSizeMsg{Width: 80, Height: 24}}
}

func (m *model) Init() tea.Cmd { return m.active.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = msg
	case tea.KeyPressMsg:
		if components.Quit.Matches(msg) {
			return m, tea.Quit
		}
	}

	next, cmd := m.active.Update(msg)
	if next == m.active {
		return m, cmd
	}

	// Bubble Tea sends resize events when the terminal changes, so size each screen on entry too.
	var resize tea.Cmd
	m.active, resize = next.Update(m.size)
	return m, tea.Batch(cmd, resize, m.active.Init())
}

func (m *model) View() tea.View { return m.active.View() }
