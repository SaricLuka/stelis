// Package components provides reusable controls and rendering for Stelis TUI screens.
package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// ScreenView gives screens a shared layout with an optional shortcut footer.
type ScreenView struct {
	Header string
	Body   string
	Footer []FooterItem
}

func (v ScreenView) Render() tea.View {
	heading := theme.Primary.Bold(true).Render(v.Header)
	content := heading + "\n\n" + v.Body
	if len(v.Footer) > 0 {
		content += "\n" + renderFooter(v.Footer)
	}
	return tea.NewView(content)
}

func renderFooter(items []FooterItem) string {
	const sidePadding = " "
	separator := " " + lipgloss.NewStyle().Faint(true).Render("│") + " "
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.String()
	}
	content := strings.Join(labels, separator)
	// Lip Gloss measures terminal columns, accounting for styled text and wide characters.
	width := lipgloss.Width(content) + 2*len(sidePadding)
	divider := lipgloss.NewStyle().UnderlineSpaces(true).Render(strings.Repeat(" ", width))
	return divider + "\n" + sidePadding + content
}
