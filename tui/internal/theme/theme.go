// Package theme defines styles shared by terminal screens.
package theme

import (
	"image/color"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

const (
	primaryColor   = "89" // xterm-256 wine purple (#87005f)
	secondaryColor = "70" // xterm-256 jade green
)

const (
	FlowerPrompt = "🌸 "
	PromptIndent = "   "
)

var Foreground = color.White

// Appearance holds the style preference for one TUI run.
type Appearance struct {
	HighContrast bool
}

func (a Appearance) CanvasBackground() color.Color {
	if a.HighContrast {
		return color.Black
	}
	// Inherit the terminal background so the grid blends into its padding.
	return nil
}

func (a Appearance) Text() lipgloss.Style {
	if a.HighContrast {
		return lipgloss.NewStyle().Foreground(Foreground).Background(color.Black)
	}
	return lipgloss.NewStyle()
}

func (a Appearance) Accent() lipgloss.Style {
	if a.HighContrast {
		return a.Text().Bold(true)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(primaryColor))
}

func (a Appearance) SecondaryAccent() lipgloss.Style {
	if a.HighContrast {
		return a.Text()
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(secondaryColor))
}

func (a Appearance) Selection() lipgloss.Style {
	if a.HighContrast {
		return lipgloss.NewStyle().Foreground(color.Black).Background(Foreground).Bold(true)
	}
	return a.Accent()
}

// CredentialsForm styles the focused input and preserves Huh's focus indicator.
func (a *Appearance) CredentialsForm(isDark bool) *huh.Styles {
	styles := a.Form(isDark)
	accent := a.Accent()
	styles.Focused.Base = styles.Focused.Base.BorderForeground(accent.GetForeground())
	styles.Focused.Title = accent.Bold(true)
	styles.Blurred.Title = styles.Focused.Title
	// Replace the text input's indent with a flower only on the focused field.
	styles.Focused.TextInput.Prompt = accent.Transform(func(string) string { return FlowerPrompt })
	if !a.HighContrast {
		input := a.SecondaryAccent()
		styles.Focused.TextInput.Text = input
		styles.Focused.TextInput.Cursor = input
	}
	return styles
}

// Form styles Huh fields for the active appearance.
func (a *Appearance) Form(bool) *huh.Styles {
	if !a.HighContrast {
		styles := huh.ThemeCharm(true)
		secondary := a.SecondaryAccent()
		for _, field := range []*huh.FieldStyles{&styles.Focused, &styles.Blurred} {
			field.UnselectedOption = a.Text().Foreground(Foreground)
			field.UnselectedPrefix = field.UnselectedPrefix.Foreground(Foreground)
			field.SelectedOption = secondary
			field.SelectedPrefix = field.SelectedPrefix.Foreground(secondary.GetForeground())
		}
		return styles
	}
	styles := huh.ThemeBase(true)
	text, accent, selection := a.Text(), a.Accent(), a.Selection()
	for _, field := range []*huh.FieldStyles{&styles.Focused, &styles.Blurred} {
		field.Base = field.Base.BorderForeground(Foreground)
		field.Title = accent
		field.ErrorMessage = field.ErrorMessage.Inherit(accent)
		field.ErrorIndicator = field.ErrorIndicator.Inherit(accent)
		field.TextInput.Text = text
		field.TextInput.Placeholder = text
		field.TextInput.Prompt = text
		field.TextInput.Cursor = lipgloss.NewStyle().Foreground(Foreground)
		field.FocusedButton = selection.Padding(0, 2).MarginRight(1)
		field.BlurredButton = text.Padding(0, 2).MarginRight(1)
	}
	return styles
}
