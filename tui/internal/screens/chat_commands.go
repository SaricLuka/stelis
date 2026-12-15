package screens

import (
	"context"
	"errors"
	"fmt"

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

type chatChoicesUnauthorized struct {
	origin screen
	err    error
}

// The chat list and open chats share the same connection and model pickers.
type chatMenu struct {
	chats  *chatsScreen
	active *chatScreen
}

func (m chatMenu) origin() screen {
	if m.active != nil {
		return m.active
	}
	return m.chats
}

func (m chatMenu) busy() bool { return m.active != nil && m.active.busy() }

func (m chatMenu) saveTarget(target contracts.ChatTarget) command.Output {
	var id int64
	if m.active != nil {
		id = m.active.chat.ID
		if id == 0 {
			// Draft choices belong to this composer and must not overwrite the defaults.
			m.active.chat.ConnectionID, m.active.chat.Model = target.ConnectionID, target.Model
			return command.Output{}
		}
	}
	if err := m.chats.saveTarget(id, target); err != nil {
		return command.Error("Unable to save the choice.")
	}
	return command.Output{}
}

func (m chatMenu) loadChoices(heading string, load func(context.Context) (command.Output, error)) command.Output {
	if m.busy() {
		return command.Error("Wait for the current request to finish.")
	}
	return command.Output{
		Heading: heading,
		Lines:   []string{"Loading choices…"},
		Load: func(ctx context.Context) command.Output {
			output, err := load(ctx)
			if errors.Is(err, backend.ErrUnauthorized) {
				return command.Output{Result: chatChoicesUnauthorized{origin: m.origin(), err: err}}
			}
			output.Heading = heading
			if err != nil {
				output.Lines = []string{fmt.Sprintf("Unable to load choices (%v).", err)}
			}
			return output
		},
	}
}

func (m chatMenu) saveChanges(save func(context.Context) (tea.Msg, error)) command.Output {
	return command.Output{Heading: "Saving changes…", Saving: true, Load: func(ctx context.Context) command.Output {
		result, err := save(ctx)
		if errors.Is(err, backend.ErrUnauthorized) {
			return command.Output{Result: chatChoicesUnauthorized{origin: m.origin(), err: err}}
		}
		if err != nil {
			return command.Error(fmt.Sprintf("Unable to save changes (%v).", err))
		}
		return command.Output{Result: result}
	}}
}

func (m chatMenu) openModels(id int64) command.Output {
	heading := "Choose model"
	if m.active == nil {
		heading = "Default chat (2/2) · Choose model for " + components.TerminalLine(m.chats.connectionNames[id])
	}
	return m.loadChoices(heading, func(ctx context.Context) (command.Output, error) { return m.modelChoices(ctx, id) })
}

func (m chatMenu) defaultCommand() command.Command {
	return command.Command{
		Name: "default-chat", Description: "Choose the default connection and model for new chats.",
		Open: func(command.Catalog) command.Output {
			return m.loadChoices("Default chat (1/2) · Choose connection", m.providerChoices)
		},
	}
}

func (m chatMenu) providerCommand() command.Command {
	return command.Command{
		Name: "provider", Description: "Choose one of your saved API connections.",
		Open: func(command.Catalog) command.Output {
			return m.loadChoices("Choose provider connection", m.providerChoices)
		},
	}
}

func (m chatMenu) modelCommand() command.Command {
	return command.Command{
		Name: "model", Description: "Choose an available model or enter its ID.",
		Open: func(command.Catalog) command.Output {
			id := m.active.target().ConnectionID
			if id <= 0 {
				return command.Error("Choose a provider with /provider first.")
			}
			return m.openModels(id)
		},
	}
}

func (m chatMenu) chooseConnection(id int64) command.Output {
	if m.active == nil {
		// Commit both defaults only after the user picks or enters a model.
		return m.openModels(id)
	}
	target := m.active.target()
	if id != target.ConnectionID {
		target = contracts.ChatTarget{ConnectionID: id}
	}
	return m.saveTarget(target)
}

func connectionLabel(c models.Connection) string {
	return fmt.Sprintf("#%d %s", c.ID, components.TerminalLine(c.Name))
}

func (m chatMenu) providerChoices(ctx context.Context) (command.Output, error) {
	client, token := m.chats.menu.client, m.chats.session.Token
	var menu command.Output
	connections, err := client.ListConnections(ctx, token)
	if err != nil {
		return menu, err
	}
	if len(connections) == 0 {
		menu.Lines = []string{"No connections. Use /connection to create one."}
		return menu, nil
	}
	providers, err := client.ListProviders(ctx, token)
	if err != nil {
		return menu, err
	}
	providerNames := make(map[int64]string, len(providers))
	for _, provider := range providers {
		providerNames[provider.ID] = provider.Name
	}
	if m.active != nil && m.active.chat.ID != 0 {
		menu.Lines = []string{"The selected provider receives this chat’s history on the next message."}
	}
	for _, connection := range connections {
		label := connectionLabel(connection)
		if provider := providerNames[connection.ProviderID]; provider != "" {
			label += " · " + components.TerminalLine(provider)
		}
		menu.Choices = append(menu.Choices, command.Choice{
			Label: label,
			Select: func() command.Output {
				m.chats.connectionNames[connection.ID] = connection.Name
				return m.chooseConnection(connection.ID)
			},
		})
	}
	return menu, nil
}

func (m chatMenu) modelChoices(ctx context.Context, connectionID int64) (command.Output, error) {
	save := func(modelID string) command.Output {
		return m.saveTarget(contracts.ChatTarget{ConnectionID: connectionID, Model: modelID})
	}
	var menu command.Output
	models, err := m.chats.menu.client.ListModels(ctx, m.chats.session.Token, connectionID)
	for _, model := range models {
		if len(validations.ChatModel(model.ID)) != 0 {
			continue
		}
		label := model.ID
		if model.Name != "" && model.Name != model.ID {
			label += " · " + model.Name
		}
		menu.Choices = append(menu.Choices, command.Choice{
			Label:  components.TerminalLine(label),
			Select: func() command.Output { return save(model.ID) },
		})
	}
	if len(menu.Choices) == 0 {
		menu.Lines = []string{"No models returned."}
	}
	menu.Choices = append(menu.Choices, command.Choice{
		Label: "Enter model ID…",
		Select: func() command.Output {
			var modelID string
			return command.Output{Heading: "Enter model ID", Form: &command.Form{
				Fields: func() []huh.Field {
					return []huh.Field{huh.NewInput().Prompt(theme.PromptIndent).Value(&modelID).
						Validate(components.FieldValidator(validations.ChatModel))}
				},
				Submit: func() command.Output { return save(modelID) },
			}}
		},
	})
	return menu, err
}
