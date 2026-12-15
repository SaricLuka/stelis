package components

import (
	"strings"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// Panel presents input followed by its details and shortcuts beneath the screen body.
type Panel struct {
	Input        string
	Heading      string
	Lines        []string
	Options      *MenuList
	FooterStatus string
	Shortcuts    []FooterItem
}

const maxPanelOptionRows = 3

func (p Panel) layout(appearance theme.Appearance, width, height, minBody int) string {
	heading := clipLines(appearance.Accent().Bold(true).Render(p.Heading), width, 1)
	input := clipLines(p.Input, width, 1)
	// On short terminals, leave room for the filter, one choice, and a shortcut.
	if input != "" && height < 4 {
		heading = ""
	}
	top := joinBlocks(heading, input)
	shortcuts := p.Shortcuts
	if p.FooterStatus != "" {
		shortcuts = append([]FooterItem{footerText(p.FooterStatus)}, shortcuts...)
	}
	optionCount := 0
	if p.Options != nil {
		shortcuts = p.Options.withPosition(shortcuts)
		optionCount = len(p.Options.VisibleItems())
	}
	hints := shortcutLabels(shortcuts, width)

	// Reserve room for options and one shortcut row before the screen body.
	rows := height - blockRows(top)
	minHints := min(blockRows(hints), 1, max(0, rows-1))
	minDetails := 1
	if optionCount > 0 {
		minDetails = min(maxPanelOptionRows, optionCount)
		if len(p.Lines) != 0 {
			minDetails++
		}
	}
	minDetails = min(minDetails, rows-minHints)
	bodyRows := min(minBody, rows-minDetails-minHints)
	hints = clipLines(hints, width, rows-minDetails-bodyRows)
	details := p.details(width, rows-bodyRows-blockRows(hints), optionCount)
	return joinBlocks(top, details, hints)
}

func (p Panel) details(width, rows, optionCount int) string {
	if rows <= 0 {
		return ""
	}
	lines := strings.Join(p.Lines, "\n")
	if optionCount == 0 {
		return wrapLines(lines, width, rows)
	}
	status := wrapLines(lines, width, max(0, rows-1))
	rows -= blockRows(status)

	// Bubbles repaginates on resize. Size a copy so rendering leaves the
	// interactive list's page and selection alone.
	options := *p.Options
	rows = min(maxPanelOptionRows, rows, optionCount)
	options.SetSize(width, rows)
	return joinBlocks(status, clipLines(options.View(), width, rows))
}
