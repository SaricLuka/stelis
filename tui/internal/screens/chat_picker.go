package screens

import (
	"context"
	"errors"
	"fmt"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/validations"
	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

func chatChoiceCommands(origin screen, chats *chatsScreen, chatID int64, target contracts.ChatTarget, busy func() bool) command.Catalog {
	prefix := ""
	if chatID == 0 {
		prefix = "default-"
	}
	providerName, modelName := prefix+"provider", prefix+"model"
	open := func(choosingModel bool) command.Output {
		return command.Output{Cmd: func() tea.Msg {
			return &chatPicker{
				origin: origin, chats: chats, chatID: chatID, target: target,
				choosingModel: choosingModel,
			}
		}}
	}
	return command.Catalog{
		{
			Name: providerName, Usage: "/" + providerName,
			Description: "Choose one of your saved API connections.",
			Run: func(args []string, _ command.Catalog) command.Output {
				if len(args) != 0 {
					return command.Error("Usage: /" + providerName)
				}
				if busy() {
					return command.Error("Wait for the current request to finish.")
				}
				return open(false)
			},
		},
		{
			Name: modelName, Usage: "/" + modelName + " [model-id]",
			Description: "Choose an available model or enter its ID.",
			Run: func(args []string, _ command.Catalog) command.Output {
				if len(args) > 1 {
					return command.Error("Usage: /" + modelName + " [model-id]")
				}
				if busy() {
					return command.Error("Wait for the current request to finish.")
				}
				if target.ConnectionID <= 0 {
					return command.Error("Choose a provider with /" + providerName + " first.")
				}
				if len(args) == 0 {
					return open(true)
				}
				if issues := validations.ChatModel(args[0]); len(issues) != 0 {
					return command.Error(issues[0])
				}
				updated := contracts.ChatTarget{ConnectionID: target.ConnectionID, Model: args[0]}
				if err := chats.saveTarget(chatID, updated); err != nil {
					return command.Error("Unable to save the model.")
				}
				return command.Output{}
			},
		},
	}
}

type chatChoice struct {
	target         contracts.ChatTarget
	label          string
	connectionName string
}

func (item chatChoice) FilterValue() string {
	return components.TerminalLine(item.label)
}

type chatChoicesLoaded struct {
	screen *chatPicker
	items  []list.Item
	err    error
}

type chatPicker struct {
	origin        screen
	chats         *chatsScreen
	chatID        int64
	target        contracts.ChatTarget
	choosingModel bool
	items         components.MenuList
	cancel        context.CancelFunc
	status        string
}

func (*chatPicker) commandScreen() command.Screen { return command.ChatPicker }

func (s *chatPicker) Init() tea.Cmd {
	s.items = components.NewMenuList(nil, s.chats.menu.appearance, components.ListMove)
	s.status = "Loading choices…"
	ctx, cancel := context.WithCancel(s.chats.menu.ctx)
	s.cancel = cancel
	return func() tea.Msg {
		items, err := s.loadChoices(ctx)
		return chatChoicesLoaded{screen: s, items: items, err: err}
	}
}

func (s *chatPicker) loadChoices(ctx context.Context) ([]list.Item, error) {
	client, token := s.chats.menu.client, s.chats.session.Token
	var items []list.Item
	if s.choosingModel {
		models, err := client.ListModels(ctx, token, s.target.ConnectionID)
		if err != nil {
			return nil, err
		}
		for _, model := range models {
			if len(validations.ChatModel(model.ID)) == 0 {
				label := model.ID
				if model.Name != "" && model.Name != model.ID {
					label += " · " + model.Name
				}
				items = append(items, chatChoice{
					target: contracts.ChatTarget{ConnectionID: s.target.ConnectionID, Model: model.ID},
					label:  label,
				})
			}
		}
		return items, nil
	}

	connections, err := client.ListConnections(ctx, token)
	if err != nil || len(connections) == 0 {
		return nil, err
	}
	providers, err := client.ListProviders(ctx, token)
	if err != nil {
		return nil, err
	}
	providerNames := make(map[int64]string, len(providers))
	for _, provider := range providers {
		providerNames[provider.ID] = provider.Name
	}
	for _, connection := range connections {
		target := contracts.ChatTarget{ConnectionID: connection.ID}
		if connection.ID == s.target.ConnectionID {
			target.Model = s.target.Model
		}
		label := fmt.Sprintf("#%d %s", connection.ID, connection.Name)
		if provider := providerNames[connection.ProviderID]; provider != "" {
			label += " · " + provider
		}
		items = append(items, chatChoice{target: target, label: label, connectionName: connection.Name})
	}
	return items, nil
}

func (s *chatPicker) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case chatsResult:
		// The initial chat list can finish while the default picker is open.
		next, cmd := s.chats.onChatsLoaded(msg)
		if next != s.chats {
			s.cancel()
			return next, cmd
		}
		return s, cmd
	case chatChoicesLoaded:
		if msg.screen != s {
			return s, nil
		}
		s.cancel()
		switch {
		case errors.Is(msg.err, backend.ErrUnauthorized):
			return s.chats.expiredSession(), nil
		case msg.err != nil:
			s.status = fmt.Sprintf("Unable to load choices (%v).", msg.err)
		case len(msg.items) == 0 && !s.choosingModel:
			s.status = "No connections. Create one through the Stelis API."
		case len(msg.items) == 0:
			s.status = "No models returned."
		default:
			s.status = ""
			return s, s.items.SetItems(msg.items)
		}
	case tea.KeyPressMsg:
		switch {
		case components.Back.Matches(msg):
			s.cancel()
			return s.origin, nil
		case components.Select.Matches(msg):
			choice, ok := s.items.SelectedItem().(chatChoice)
			if !ok {
				return s, nil
			}
			if err := s.chats.saveTarget(s.chatID, choice.target); err != nil {
				s.status = "Unable to save the choice."
				return s, nil
			}
			if !s.choosingModel {
				s.chats.connectionNames[choice.target.ConnectionID] = choice.connectionName
			}
			return s.origin, nil
		}
	}
	return s, s.items.Update(msg)
}

func (s *chatPicker) View() components.ScreenView {
	view := components.ScreenView{
		Header: "Choose provider connection",
		Status: s.status,
		Footer: []components.FooterItem{components.Quit, components.Back, components.Select, components.ListMove},
		Widget: &s.items,
	}
	if s.choosingModel {
		view.Header = "Choose model"
	} else if s.chatID != 0 {
		view.Body = "The selected provider receives this chat’s history on the next message."
	}
	return view
}
