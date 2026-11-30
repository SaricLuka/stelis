// Package theme defines styles shared by terminal screens.
package theme

import "charm.land/lipgloss/v2"

const accentColor = "89" // xterm-256 wine purple (#87005f)

// Accent applies the shared highlight color to text.
var Accent = lipgloss.NewStyle().Foreground(lipgloss.Color(accentColor))
