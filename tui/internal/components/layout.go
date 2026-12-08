// Package components provides reusable controls and rendering for Stelis TUI screens.
package components

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/SaricLuka/stelis/tui/internal/theme"
)

// ScreenWidget can be sized to the space left by the screen's text and shortcuts.
type ScreenWidget interface {
	View() string
	Resize(width, height int) tea.Cmd
}

// ScreenView describes a screen and any widget it contains.
type ScreenView struct {
	Header      string
	Body        string
	Status      string
	Footer      []FooterItem
	MinBodyRows int
	Widget      ScreenWidget
}

// ScreenLayout allocates the same rows for sizing widgets and rendering them.
type ScreenLayout struct {
	widget               ScreenWidget
	sidebar              *Panel
	appearance           theme.Appearance
	width, height        int
	bodyWidth, bodyTop   int
	bodyRows, widgetRows int
	header, body, status string
	footer               string
}

func (v ScreenView) Layout(appearance theme.Appearance, size tea.WindowSizeMsg, panel *Panel) ScreenLayout {
	width, height := max(1, size.Width), max(1, size.Height)
	layout := ScreenLayout{
		widget:     v.Widget,
		appearance: appearance,
		width:      width,
		height:     height,
		bodyWidth:  width,
	}
	minBody := max(1, v.MinBodyRows)
	if panel != nil {
		layout.bodyWidth, layout.footer = panel.layout(appearance, width, height, minBody)
		if layout.bodyWidth < width {
			layout.sidebar = panel
		}
	} else {
		// Leave room for one row of shortcuts even if the body needs the full terminal.
		footerRows := height - min(minBody, height-1)
		layout.footer = clipLines(shortcutLabels(v.Footer, width), width, footerRows)
	}

	rows := height - blockRows(layout.footer)
	// Use rows beyond the body's minimum for the heading, divider, and gap in that order.
	if v.Header != "" && rows > minBody {
		layout.header = clipLines(appearance.Accent().Bold(true).Render(v.Header), width, 1)
		layout.bodyTop = blockRows(layout.header)
		rows -= layout.bodyTop
	}
	if panel == nil && layout.footer != "" && rows > minBody {
		border := lipgloss.NewStyle().
			Width(width).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true)
		layout.footer = border.Render(layout.footer)
		rows -= border.GetVerticalBorderSize()
	}
	if layout.header != "" && rows > minBody {
		layout.bodyTop++
		rows--
	}
	layout.bodyRows = rows

	messageRows := rows
	if v.Widget != nil {
		messageRows = max(0, rows-minBody)
	}
	layout.body = wrapLines(v.Body, layout.bodyWidth, messageRows)
	layout.status = wrapLines(v.Status, layout.bodyWidth, messageRows-blockRows(layout.body))
	layout.widgetRows = rows - blockRows(layout.body) - blockRows(layout.status)
	return layout
}

func (l ScreenLayout) Resize() tea.Cmd {
	if l.widget == nil {
		return nil
	}
	return l.widget.Resize(l.bodyWidth, max(1, l.widgetRows))
}

func (l ScreenLayout) Render() tea.View {
	layers := []*lipgloss.Layer{
		lipgloss.NewLayer(l.header),
		lipgloss.NewLayer(l.renderBody()).Y(l.bodyTop),
		lipgloss.NewLayer(l.footer).Y(l.height - blockRows(l.footer)),
	}
	if l.sidebar != nil {
		sidebar := l.sidebar.results(panelSidebarWidth, l.bodyRows, l.appearance)
		layers = append(layers, lipgloss.NewLayer(sidebar).X(l.bodyWidth+panelGap).Y(l.bodyTop))
	}
	canvas := uv.NewScreenBuffer(l.width, l.height)
	// Match Lip Gloss's column widths for emoji and other multi-rune glyphs.
	canvas.Method = ansi.GraphemeWidth
	lipgloss.NewCompositor(layers...).Draw(canvas, canvas.Bounds())
	fillDefaultColors(canvas, l.appearance.CanvasBackground())

	view := tea.NewView(canvas.Render())
	view.AltScreen = true
	return view
}

func fillDefaultColors(canvas uv.ScreenBuffer, background color.Color) {
	// Fill unset colors, including those on spaces, without recoloring highlights.
	for _, line := range canvas.Lines {
		for i := range line {
			cell := &line[i]
			if cell.Width == 0 { // The continuation of a wide glyph uses the glyph's style.
				continue
			}
			if cell.Style.Bg == nil {
				cell.Style.Bg = background
			}
			if cell.Style.Fg == nil {
				cell.Style.Fg = theme.Foreground
			}
		}
	}
}

func (l ScreenLayout) renderBody() string {
	content := ""
	if l.widget != nil && l.widgetRows > 0 {
		content = clipLines(l.widget.View(), l.bodyWidth, l.widgetRows)
	}
	return joinBlocks(l.body, content, l.status)
}

func wrapLines(content string, width, height int) string {
	if content == "" || height <= 0 {
		return ""
	}
	return clipLines(lipgloss.Wrap(content, width, ""), width, height)
}

func clipLines(content string, width, height int) string {
	if height <= 0 {
		return ""
	}
	return lipgloss.NewStyle().MaxWidth(width).MaxHeight(height).Render(content)
}

func blockRows(content string) int {
	if content == "" {
		return 0
	}
	return lipgloss.Height(content)
}

func joinBlocks(blocks ...string) string {
	var lines []string
	for _, block := range blocks {
		if block != "" {
			lines = append(lines, block)
		}
	}
	return strings.Join(lines, "\n")
}
