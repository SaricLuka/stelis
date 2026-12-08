package builtin

import (
	"fmt"
	"strings"

	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func themeCommand(setTheme func(config.Theme) error) command.Command {
	const usage = "/theme <" + string(config.StelisTheme) + "|" + string(config.HighContrastTheme) + ">"
	return command.Command{
		Name:        "theme",
		Usage:       usage,
		Description: "Set and save the TUI theme.",
		Choices: func(previous []string, _ command.Catalog) []string {
			if len(previous) == 0 {
				return []string{string(config.StelisTheme), string(config.HighContrastTheme)}
			}
			return nil
		},
		Run: func(args []string, _ command.Catalog) command.Output {
			if len(args) != 1 {
				return command.Error("Usage: " + usage)
			}
			mode := config.Theme(strings.ToLower(args[0]))
			if mode != config.StelisTheme && mode != config.HighContrastTheme {
				return command.Error("Usage: " + usage)
			}
			if err := setTheme(mode); err != nil {
				return command.Error(fmt.Sprintf("Unable to save the theme (%v).", err))
			}
			return command.Output{}
		},
	}
}
