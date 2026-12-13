package builtin

import (
	"fmt"

	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/config"
)

func themeCommand(setTheme func(config.Theme) error) command.Command {
	return command.Command{
		Name:        "theme",
		Description: "Choose and save the TUI theme.",
		Open: func(command.Catalog) command.Output {
			menu := command.Output{Heading: "Choose a theme"}
			for _, mode := range []config.Theme{config.HighContrastTheme, config.StelisTheme} {
				menu.Choices = append(menu.Choices, command.Choice{
					Label: string(mode),
					Select: func() command.Output {
						if err := setTheme(mode); err != nil {
							return command.Error(fmt.Sprintf("Unable to save the theme (%v).", err))
						}
						return command.Output{}
					},
				})
			}
			return menu
		},
	}
}
