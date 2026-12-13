// Package builtin contains the slash commands shipped with Stelis.
package builtin

import (
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func Catalog(setTheme func(config.Theme) error, setCompactFooter func(bool) error) command.Catalog {
	return command.Catalog{helpCommand(), themeCommand(setTheme), footerCommand(setCompactFooter)}
}
