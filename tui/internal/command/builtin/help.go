package builtin

import "github.com/SaricLuka/stelis/tui/internal/command"

func helpCommand() command.Command {
	const usage = "/help [command]"
	return command.Command{
		Name:        "help",
		Usage:       usage,
		Description: "Show commands available on this screen.",
		Choices: func(previous []string, available command.Catalog) []string {
			if len(previous) == 0 {
				return available.Names()
			}
			return nil
		},
		Run: func(args []string, available command.Catalog) command.Output {
			output := command.Output{Heading: "Help"}
			switch len(args) {
			case 0:
				for _, cmd := range available {
					output.Lines = append(output.Lines, cmd.Usage, cmd.Description)
				}
			case 1:
				cmd := available.Lookup(args[0])
				if cmd == nil {
					return command.Error("Unknown help topic. Use /help to see available commands.")
				}
				output.Lines = []string{cmd.Usage, cmd.Description}
			default:
				return command.Error("Usage: " + usage)
			}
			return output
		},
	}
}
