// Package command defines slash commands and handles their input and completion.
package command

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Screen identifies a screen for command availability.
type Screen string

const (
	Main       Screen = "main"
	Login      Screen = "login"
	Register   Screen = "register"
	Health     Screen = "health"
	Settings   Screen = "settings"
	Chats      Screen = "chats"
	Chat       Screen = "chat"
	ChatPicker Screen = "chat-picker"
	Logout     Screen = "logout"
)

// Command defines a slash command. An empty Screens list makes it available everywhere.
type Command struct {
	Name, Usage, Description string
	Screens                  []Screen
	Choices                  func(previous []string, available Catalog) []string
	Run                      func(args []string, available Catalog) Output
}

type Output struct {
	Heading string
	Lines   []string
	Cmd     tea.Cmd
}

func Error(message string) Output {
	return Output{Heading: "Command error", Lines: []string{message}}
}

// Catalog is the set of commands used for completion, help, and execution.
type Catalog []Command

func (c Catalog) forScreen(screen Screen) Catalog {
	var available Catalog
	for _, cmd := range c {
		if len(cmd.Screens) == 0 || slices.Contains(cmd.Screens, screen) {
			available = append(available, cmd)
		}
	}
	slices.SortFunc(available, func(a, b Command) int { return strings.Compare(a.Name, b.Name) })
	return available
}

func (c Catalog) Names() []string {
	names := make([]string, 0, len(c))
	for _, cmd := range c {
		names = append(names, cmd.Name)
	}
	return names
}

func (c Catalog) Lookup(name string) *Command {
	for i := range c {
		if strings.EqualFold(name, c[i].Name) {
			return &c[i]
		}
	}
	return nil
}

func (c Catalog) run(input string) Output {
	words := strings.Fields(input)
	if len(words) == 0 {
		return Error("Enter a command. Use /help to see available commands.")
	}
	cmd := c.Lookup(words[0])
	if cmd == nil {
		return Error("Unknown command. Use /help to see available commands.")
	}
	return cmd.Run(words[1:], c)
}
