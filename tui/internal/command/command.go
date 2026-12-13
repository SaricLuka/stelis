// Package command defines slash commands and handles their prompts.
package command

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// Screen identifies a screen for command availability.
type Screen string

const (
	Main     Screen = "main"
	Login    Screen = "login"
	Register Screen = "register"
	Health   Screen = "health"
	Settings Screen = "settings"
	Chats    Screen = "chats"
	Chat     Screen = "chat"
	Logout   Screen = "logout"
)

// Command defines a slash command. An empty Screens list makes it available everywhere.
type Command struct {
	Name, Description string
	Screens           []Screen
	Open              func(available Catalog) Output
}

type Choice struct {
	Label  string
	Select func() Output
}

func (c Choice) FilterValue() string { return c.Label }

// Form defines text fields to show when a command needs manual input.
type Form struct {
	Fields func() []huh.Field
	Submit func() error
}

// Output presents the next step of a command. An empty output closes the prompt.
type Output struct {
	Heading string
	Lines   []string
	Choices []Choice
	Form    *Form
	Load    func(context.Context) Output
	Cmd     tea.Cmd
	failure string
}

func Error(message string) Output {
	return Output{failure: message}
}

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
