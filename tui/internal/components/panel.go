package components

import (
	"strings"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// Panel presents input and its details beside or below a screen's body.
type Panel struct {
	Input     string
	Heading   string
	Lines     []string
	Options   *MenuList
	Shortcuts []FooterItem
}

const (
	panelGap          = 3
	panelSidebarWidth = 30
)

func (p Panel) layout(appearance theme.Appearance, width, height, minBody int) (bodyWidth int, bottom string) {
	const sidebarMinWidth = 64
	input := clipLines(p.Input, width, 1)
	hints := shortcutLabels(p.Shortcuts, width)

	if width >= sidebarMinWidth && height >= 4 {
		// Keep the command shortcuts visible even when the screen body needs more rows.
		return width - panelSidebarWidth - panelGap, joinBlocks(input, clipLines(hints, width, max(1, height-1-minBody)))
	}

	// Keep two detail rows if possible, then reserve space for the screen body.
	// Shortcuts use any space left over before giving spare rows back to details.
	rows := height - blockRows(input)
	minDetails := min(2, rows)
	contentRows := min(minBody, rows-minDetails)
	hints = clipLines(hints, width, rows-minDetails-contentRows)
	details := p.results(width, rows-contentRows-blockRows(hints), appearance)
	return width, joinBlocks(input, details, hints)
}

func (p Panel) results(width, rows int, appearance theme.Appearance) string {
	if rows <= 0 {
		return ""
	}
	heading := clipLines(appearance.Accent().Bold(true).Render(p.Heading), width, 1)
	if p.Options != nil && rows == 1 {
		heading = "" // Show the selected suggestion when only one row fits.
	}
	rows -= blockRows(heading)
	if p.Options == nil {
		return joinBlocks(heading, wrapLines(strings.Join(p.Lines, "\n"), width, rows))
	}

	// Bubbles repaginates on resize. Size a copy so rendering leaves the
	// interactive list's page and selection alone.
	suggestions := *p.Options
	suggestions.SetSize(width, min(rows, len(suggestions.Items())))
	return joinBlocks(heading, clipLines(suggestions.View(), width, rows))
}
