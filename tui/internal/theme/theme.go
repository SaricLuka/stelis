// Package theme defines styles shared by terminal screens.
package theme

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

const (
	primaryColor   = "89" // xterm-256 wine purple (#87005f)
	secondaryColor = "70" // xterm-256 jade green
)

// Primary applies the shared highlight color to text.
var Primary = lipgloss.NewStyle().Foreground(lipgloss.Color(primaryColor))

const (
	FlowerPrompt = "🌸 "
	PromptIndent = "   "
)

// LoginForm pairs wine-colored fields with a jade cursor.
var LoginForm = huh.ThemeFunc(func(isDark bool) *huh.Styles {
	styles := huh.ThemeCharm(isDark)
	styles.Focused.Base = styles.Focused.Base.BorderForeground(Primary.GetForeground())
	styles.Focused.Title = Primary.Bold(true)
	styles.Blurred.Title = styles.Focused.Title
	// Replace the text input's indent with a flower only on the focused field.
	styles.Focused.TextInput.Prompt = Primary.Transform(func(string) string { return FlowerPrompt })
	styles.Focused.TextInput.Text = Primary
	styles.Focused.TextInput.Cursor = lipgloss.NewStyle().Foreground(lipgloss.Color(secondaryColor))
	return styles
})
