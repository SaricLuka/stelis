package builtin

import "github.com/SaricLuka/stelis/tui/internal/command"

func helpCommand() command.Command {
	return command.Command{
		Name:        "help",
		Description: "Show help for commands on this screen.",
		Open: func(available command.Catalog) command.Output {
			choices := make([]command.Choice, 0, len(available)+1)
			choices = append(choices, command.Choice{
				Label: "All commands",
				Select: func() command.Output {
					output := command.Output{Heading: "Commands on this screen"}
					for _, cmd := range available {
						output.Lines = append(output.Lines, "/"+cmd.Name+" · "+cmd.Description)
					}
					return output
				},
			})
			for _, cmd := range available {
				choices = append(choices, command.Choice{
					Label: "/" + cmd.Name,
					Select: func() command.Output {
						return command.Output{Heading: "/" + cmd.Name, Lines: []string{cmd.Description}}
					},
				})
			}
			return command.Output{Heading: "Choose a help topic", Choices: choices}
		},
	}
}
