package screens

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
	"github.com/SaricLuka/stelis/tui/internal/theme"
)

const (
	providerChoiceHeading = "Choose provider connection"
	modelChoiceHeading    = "Choose model"
)

type chatChoicesUnauthorized struct {
	origin screen
	err    error
}

func chatChoiceCommands(origin screen, chats *chatsScreen, chatID int64, target contracts.ChatTarget, busy func() bool) command.Catalog {
	prefix := ""
	if chatID == 0 {
		prefix = "default-"
	}
	providerName, modelName := prefix+"provider", prefix+"model"
	open := func(heading string, load func(context.Context) (command.Output, error)) command.Output {
		if busy() {
			return command.Error("Wait for the current request to finish.")
		}
		return command.Output{
			Heading: heading,
			Lines:   []string{"Loading choices…"},
			Load: func(ctx context.Context) command.Output {
				output, err := load(ctx)
				if errors.Is(err, backend.ErrUnauthorized) {
					return command.Output{Cmd: func() tea.Msg { return chatChoicesUnauthorized{origin: origin, err: err} }}
				}
				if err != nil {
					output.Lines = []string{fmt.Sprintf("Unable to load choices (%v).", err)}
				}
				return output
			},
		}
	}
	return command.Catalog{
		{
			Name: providerName, Description: "Choose one of your saved API connections.",
			Open: func(command.Catalog) command.Output {
				return open(providerChoiceHeading, func(ctx context.Context) (command.Output, error) {
					return chats.providerChoices(ctx, chatID, target)
				})
			},
		},
		{
			Name: modelName, Description: "Choose an available model or enter its ID.",
			Open: func(command.Catalog) command.Output {
				if target.ConnectionID <= 0 {
					return command.Error("Choose a provider with /" + providerName + " first.")
				}
				return open(modelChoiceHeading, func(ctx context.Context) (command.Output, error) {
					return chats.modelChoices(ctx, chatID, target.ConnectionID)
				})
			},
		},
	}
}

func (s *chatsScreen) providerChoices(ctx context.Context, chatID int64, current contracts.ChatTarget) (command.Output, error) {
	client, token := s.menu.client, s.session.Token
	menu := command.Output{Heading: providerChoiceHeading}
	connections, err := client.ListConnections(ctx, token)
	if err != nil {
		return menu, err
	}
	if len(connections) == 0 {
		menu.Lines = []string{"No connections. Create one through the Stelis API."}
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
	if chatID != 0 {
		menu.Lines = []string{"The selected provider receives this chat’s history on the next message."}
	}
	for _, connection := range connections {
		target := contracts.ChatTarget{ConnectionID: connection.ID}
		if connection.ID == current.ConnectionID {
			target.Model = current.Model
		}
		label := fmt.Sprintf("#%d %s", connection.ID, connection.Name)
		if provider := providerNames[connection.ProviderID]; provider != "" {
			label += " · " + provider
		}
		menu.Choices = append(menu.Choices, command.Choice{
			Label: components.TerminalLine(label),
			Select: func() command.Output {
				if err := s.saveTarget(chatID, target); err != nil {
					return command.Error("Unable to save the choice.")
				}
				s.connectionNames[connection.ID] = connection.Name
				return command.Output{}
			},
		})
	}
	return menu, nil
}

func (s *chatsScreen) modelChoices(ctx context.Context, chatID, connectionID int64) (command.Output, error) {
	save := func(modelID string) error {
		return s.saveTarget(chatID, contracts.ChatTarget{ConnectionID: connectionID, Model: modelID})
	}
	menu := command.Output{Heading: modelChoiceHeading}
	models, err := s.menu.client.ListModels(ctx, s.session.Token, connectionID)
	for _, model := range models {
		if len(validations.ChatModel(model.ID)) != 0 {
			continue
		}
		label := model.ID
		if model.Name != "" && model.Name != model.ID {
			label += " · " + model.Name
		}
		menu.Choices = append(menu.Choices, command.Choice{
			Label: components.TerminalLine(label),
			Select: func() command.Output {
				if err := save(model.ID); err != nil {
					return command.Error("Unable to save the choice.")
				}
				return command.Output{}
			},
		})
	}
	if len(menu.Choices) == 0 {
		menu.Lines = []string{"No models returned."}
	}
	menu.Choices = append(menu.Choices, command.Choice{
		Label: "Enter model ID…",
		Select: func() command.Output {
			var modelID string
			return command.Output{
				Form: &command.Form{
					Fields: func() []huh.Field {
						return []huh.Field{huh.NewInput().
							Title("Enter model ID").
							Prompt(theme.PromptIndent).
							Value(&modelID).
							Validate(components.FieldValidator(validations.ChatModel))}
					},
					Submit: func() error {
						if err := save(modelID); err != nil {
							return errors.New("unable to save the model")
						}
						return nil
					},
				},
			}
		},
	})
	return menu, err
}
