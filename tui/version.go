package tui

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var version string

// Version returns the frontend version embedded at build time.
func Version() string {
	return strings.TrimSpace(version)
}
