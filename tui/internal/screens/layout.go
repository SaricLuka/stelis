package screens

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

type screenView struct {
	header       string
	body         string
	footerExtras []string
}

func (v screenView) render() tea.View {
	heading := theme.Accent.Bold(true).Render(v.header)
	return tea.NewView(heading + "\n\n" + v.body + "\n" + renderFooter(v.footerExtras))
}

func renderFooter(extras []string) string {
	const sidePadding = " "
	actions := slices.Concat([]string{"Quit: Ctrl+C", "Back: Esc/←/A"}, extras)
	separator := " " + lipgloss.NewStyle().Faint(true).Render("│") + " "
	shortcuts := strings.Join(actions, separator)
	width := lipgloss.Width(shortcuts) + 2*len(sidePadding)
	divider := lipgloss.NewStyle().UnderlineSpaces(true).Render(strings.Repeat(" ", width))
	return divider + "\n" + sidePadding + shortcuts
}
