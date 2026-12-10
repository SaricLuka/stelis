package components

import (
	"strings"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// Panel presents input followed by its details and shortcuts beneath the screen body.
type Panel struct {
	Input     string
	Heading   string
	Lines     []string
	Options   *MenuList
	Shortcuts []FooterItem
}

const maxSuggestionRows = 3

func (p Panel) layout(appearance theme.Appearance, width, height, minBody int) string {
	input := clipLines(p.Input, width, 1)
	hints := shortcutLabels(p.Shortcuts, width)

	// Reserve room for suggestions and one shortcut row before the screen body.
	rows := height - blockRows(input)
	minHints := min(blockRows(hints), 1, max(0, rows-1))
	minDetails := 2
	if p.Options != nil {
		minDetails = min(maxSuggestionRows, len(p.Options.Items()))
	}
	minDetails = min(minDetails, rows-minHints)
	bodyRows := min(minBody, rows-minDetails-minHints)
	hints = clipLines(hints, width, rows-minDetails-bodyRows)
	details := p.details(appearance, width, rows-bodyRows-blockRows(hints))
	return joinBlocks(input, details, hints)
}

func (p Panel) details(appearance theme.Appearance, width, rows int) string {
	if rows <= 0 {
		return ""
	}
	if p.Options == nil {
		heading := clipLines(appearance.Accent().Bold(true).Render(p.Heading), width, 1)
		rows -= blockRows(heading)
		return joinBlocks(heading, wrapLines(strings.Join(p.Lines, "\n"), width, rows))
	}

	// Bubbles repaginates on resize. Size a copy so rendering leaves the
	// interactive list's page and selection alone.
	suggestions := *p.Options
	rows = min(maxSuggestionRows, rows, len(suggestions.Items()))
	suggestions.SetSize(width, rows)
	return clipLines(suggestions.View(), width, rows)
}
