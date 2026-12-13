package builtin

import (
	"fmt"

	"github.com/SaricLuka/stelis/tui/internal/command"
)

func footerCommand(setCompactFooter func(bool) error) command.Command {
	return command.Command{
		Name:        "footer",
		Description: "Show or hide all keyboard shortcut labels in the footer.",
		Open: func(command.Catalog) command.Output {
			menu := command.Output{Heading: "Choose a footer style"}
			for _, style := range []struct {
				label   string
				compact bool
			}{
				{label: "Compact", compact: true},
				{label: "Full", compact: false},
			} {
				menu.Choices = append(menu.Choices, command.Choice{
					Label: style.label,
					Select: func() command.Output {
						if err := setCompactFooter(style.compact); err != nil {
							return command.Error(fmt.Sprintf("Unable to save the footer style (%v).", err))
						}
						return command.Output{}
					},
				})
			}
			return menu
		},
	}
}
