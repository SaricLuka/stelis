package components

import (
	"strings"
	"unicode"
)

// TerminalLine makes server text safe to display on a single row.
func TerminalLine(text string) string {
	return strings.Join(strings.Fields(TerminalText(text)), " ")
}

// TerminalText removes controls from server text before it reaches the renderer.
func TerminalText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n':
			return '\n'
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r):
			return -1
		default:
			return r
		}
	}, text)
}
