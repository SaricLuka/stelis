package screens

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

func (m chatMenu) connectionCommand() command.Command {
	return command.Command{
		Name: "connection", Description: "Create, edit or delete an API connection.",
		Open: func(command.Catalog) command.Output {
			if m.busy() || m.chats.state == chatsLoading {
				return command.Error("Wait for the current request to finish.")
			}
			return command.Output{Heading: "API connections", Choices: []command.Choice{
				{Label: "New connection", Select: func() command.Output { return m.providers(0) }},
				m.connectionAction("Edit connection", func(c models.Connection) command.Output { return m.providers(c.ID) }),
				m.connectionAction("Delete connection", m.confirmDeleteConnection),
			}}
		},
	}
}

func (m chatMenu) connectionAction(heading string, choose func(models.Connection) command.Output) command.Choice {
	return command.Choice{Label: heading, Select: func() command.Output {
		return m.loadChoices(heading, func(ctx context.Context) (command.Output, error) {
			return m.connectionChoices(ctx, choose)
		})
	}}
}

func (m chatMenu) connectionChoices(ctx context.Context, choose func(models.Connection) command.Output) (command.Output, error) {
	connections, err := m.chats.menu.client.ListConnections(ctx, m.chats.session.Token)
	if err != nil {
		return command.Output{}, err
	}
	var menu command.Output
	if len(connections) == 0 {
		menu.Lines = []string{"No saved connections."}
	}
	for _, c := range connections {
		menu.Choices = append(menu.Choices, command.Choice{
			Label:  connectionLabel(c),
			Select: func() command.Output { return choose(c) },
		})
	}
	return menu, nil
}

func (m chatMenu) confirmDeleteConnection(c models.Connection) command.Output {
	return command.ConfirmDeletion("Delete connection?", connectionLabel(c),
		"This permanently deletes its chats and messages.",
		func() command.Output { return m.writeConnection(c, nil) })
}

func (m chatMenu) providers(id int64) command.Output {
	return m.loadChoices("Choose a provider", func(ctx context.Context) (command.Output, error) {
		client, token := m.chats.menu.client, m.chats.session.Token
		var current models.Connection
		if id != 0 {
			var err error
			current, err = client.GetConnection(ctx, token, id)
			if err != nil {
				return command.Output{}, err
			}
		}
		providers, err := client.ListProviders(ctx, token)
		if err != nil {
			return command.Output{}, err
		}
		var menu command.Output
		if len(providers) == 0 {
			menu.Lines = []string{"No providers available."}
		}
		for _, provider := range providers {
			choice := command.Choice{
				Label:  components.TerminalLine(provider.Name),
				Select: func() command.Output { return m.editConnection(current, provider) },
			}
			if provider.ID == current.ProviderID {
				choice.Label += " (current)"
				menu.Choices = append([]command.Choice{choice}, menu.Choices...)
			} else {
				menu.Choices = append(menu.Choices, choice)
			}
		}
		return menu, nil
	})
}

func (m chatMenu) editConnection(current models.Connection, provider models.Provider) command.Output {
	heading := "New connection"
	if current.ID != 0 {
		heading = "Edit connection"
	}
	heading += " · " + components.TerminalLine(provider.Name)
	notice := "API key optional. Enter your account password only with a new key."
	if current.ID != 0 && current.ProviderID != provider.ID {
		notice = "Changing provider clears the old key. This provider will receive chat history on the next message."
	} else if current.HasToken {
		return command.Output{Heading: heading, Choices: []command.Choice{
			{Label: "Keep or replace saved API key", Select: func() command.Output {
				return m.connectionForm(current, provider.ID, heading, "Leave the API key blank to keep the saved key.", false)
			}},
			{Label: "Remove saved API key", Select: func() command.Output {
				return m.connectionForm(current, provider.ID, heading, "Saving will remove the API key.", true)
			}},
		}}
	}
	return m.connectionForm(current, provider.ID, heading, notice, false)
}

func (m chatMenu) connectionForm(current models.Connection, providerID int64, heading, notice string, remove bool) command.Output {
	// Preserve repeated spaces in the editable name while removing terminal controls.
	name := strings.ReplaceAll(components.TerminalText(current.Name), "\n", " ")
	var key, password string
	return command.Output{Heading: heading, Lines: []string{notice}, Form: &command.Form{
		Fields: func() []huh.Field {
			fields := []huh.Field{
				huh.NewInput().Title("Connection name").
					Prompt(theme.PromptIndent).Value(&name).
					Validate(components.FieldValidator(validations.ConnectionName)),
			}
			if remove {
				return fields
			}
			return append(fields,
				huh.NewInput().Title("New API key (optional)").
					Prompt(theme.PromptIndent).EchoMode(huh.EchoModePassword).Value(&key).
					Validate(components.FieldValidator(validations.APIToken)),
				huh.NewInput().Title("Account password (required for a new key)").
					Prompt(theme.PromptIndent).EchoMode(huh.EchoModePassword).Value(&password).
					Validate(func(value string) error {
						if strings.TrimSpace(key) == "" {
							return nil
						}
						if value == "" {
							return errors.New("Enter your account password to save the key.")
						}
						return components.FieldValidator(validations.Password)(value)
					}))
		},
		Submit: func() command.Output {
			settings := contracts.ConnectionSettings{Name: name, ProviderID: providerID}
			if remove {
				settings.Token = new(string)
			} else if strings.TrimSpace(key) != "" {
				settings.Token = &key
				settings.Password = password
			}
			return m.writeConnection(current, &settings)
		},
	}}
}

type connectionChanged struct {
	origin          screen
	previous, saved models.Connection
}

func (m chatMenu) writeConnection(current models.Connection, settings *contracts.ConnectionSettings) command.Output {
	return command.Output{Heading: "Saving changes…", Saving: true, Load: func(ctx context.Context) command.Output {
		client, token := m.chats.menu.client, m.chats.session.Token
		result := connectionChanged{origin: m.origin(), previous: current}
		var err error
		switch {
		case settings == nil:
			err = client.DeleteConnection(ctx, token, current.ID)
		case current.ID == 0:
			result.saved, err = client.CreateConnection(ctx, token, *settings)
		default:
			result.saved, err = client.UpdateConnection(ctx, token, current.ID, *settings)
		}
		if errors.Is(err, backend.ErrUnauthorized) {
			return command.Output{Result: chatChoicesUnauthorized{origin: m.origin(), err: err}}
		}
		if err != nil {
			return command.Error(fmt.Sprintf("Unable to save changes (%v).", err))
		}
		return command.Output{Result: result}
	}}
}

func (s *chatsScreen) onConnectionChanged(change connectionChanged) (screen, tea.Cmd) {
	next := change.origin
	status := "Connection saved."
	var cmd tea.Cmd
	old, saved := change.previous, change.saved
	deleted := saved.ID == 0
	if deleted {
		status = "Connection deleted."
		delete(s.connectionNames, old.ID)
	} else {
		s.connectionNames[saved.ID] = saved.Name
	}
	if old.ID != 0 && (deleted || old.ProviderID != saved.ProviderID) {
		cmd = s.resetConnectionTargets(old.ID, deleted)
		if chat, ok := next.(*chatScreen); ok && chat.chat.ConnectionID == old.ID {
			switch {
			case chat.chat.ID == 0:
				chat.chat.Model = ""
				if deleted {
					chat.chat.ConnectionID = 0
				}
			case deleted:
				next = s
			}
		}
	}
	if chat, ok := next.(*chatScreen); ok {
		chat.status = status
	} else {
		s.status = status
	}
	return next, cmd
}

// The database cascades deletion to chats on their original connection.
// Local overrides may also refer to the connection from unrelated chats.
func (s *chatsScreen) resetConnectionTargets(id int64, deleted bool) tea.Cmd {
	prefs := s.copyPreferences()
	replacement := contracts.ChatTarget{ConnectionID: id}
	if deleted {
		replacement = contracts.ChatTarget{}
	}
	if prefs.Default.ConnectionID == id {
		prefs.Default = replacement
	}
	for chatID, target := range prefs.Chats {
		if target.ConnectionID == id {
			prefs.Chats[chatID] = replacement
		}
	}

	removed := make(map[int64]bool)
	for _, item := range s.items.Items() {
		chat, ok := item.(savedChat)
		if !ok || chat.ConnectionID != id {
			continue
		}
		if deleted {
			removed[chat.ID] = true
		} else if _, overridden := prefs.Chats[chat.ID]; !overridden {
			prefs.Chats[chat.ID] = replacement
		}
	}
	return s.applyChatChanges(prefs, removed)
}
