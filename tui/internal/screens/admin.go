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

// Keep the identity with the commands from this lookup, never across prompts.
type adminMenu struct {
	chatMenu
	info contracts.SessionInfo
}

func (s *chatsScreen) adminCommands(ctx context.Context) (command.Catalog, tea.Msg) {
	info, err := s.menu.client.SessionInfo(ctx, s.session.Token)
	if errors.Is(err, backend.ErrUnauthorized) {
		return nil, chatChoicesUnauthorized{origin: s, err: err}
	}
	if err != nil || info.Role != "admin" {
		return nil, nil
	}
	menu := adminMenu{chatMenu: chatMenu{chats: s}, info: info}
	return command.Catalog{menu.usersCommand(), menu.addProviderCommand()}, nil
}

type adminChanged struct {
	screen *chatsScreen
	status string
	logout bool
}

func (m adminMenu) usersCommand() command.Command {
	return command.Command{
		Name: "users", Description: "Manage users, roles and sessions.",
		Open: func(command.Catalog) command.Output {
			return m.loadChoices("Users", m.userChoices)
		},
	}
}

func (m adminMenu) userChoices(ctx context.Context) (command.Output, error) {
	client, token := m.chats.menu.client, m.chats.session.Token
	users, err := client.ListUsers(ctx, token)
	if err != nil {
		return command.Output{}, err
	}
	if len(users) == 0 {
		return command.Output{Lines: []string{"No users."}}, nil
	}
	roles, err := client.ListRoles(ctx, token)
	if err != nil {
		return command.Output{}, err
	}
	names := make(map[int64]string, len(roles))
	for _, role := range roles {
		names[role.ID] = components.TerminalLine(role.Name)
	}
	var menu command.Output
	for _, user := range users {
		label := fmt.Sprintf("#%d %s · %s", user.ID, components.TerminalLine(user.Username), names[user.RoleID])
		if user.ID == m.info.UserID {
			label += " (you)"
		}
		menu.Choices = append(menu.Choices, command.Choice{Label: label, Select: func() command.Output {
			return m.userActions(user, label, roles)
		}})
	}
	return menu, nil
}

func (m adminMenu) userActions(user models.User, label string, roles contracts.Roles) command.Output {
	return command.Output{Heading: label, Choices: []command.Choice{
		{Label: "Sessions", Select: func() command.Output {
			return m.loadChoices("Sessions · "+label, func(ctx context.Context) (command.Output, error) {
				return m.sessionChoices(ctx, user.ID, label)
			})
		}},
		{Label: "Change role", Select: func() command.Output {
			return m.roleChoices(user, label, roles)
		}},
		{Label: "Delete user", Select: func() command.Output {
			remove := m.saveChanges(func(ctx context.Context) (tea.Msg, error) {
				err := m.chats.menu.client.DeleteUser(ctx, m.chats.session.Token, user.ID)
				return adminChanged{screen: m.chats, status: "User deleted.", logout: user.ID == m.info.UserID}, err
			})
			return command.ConfirmDeletion("Delete user?", label,
				"This permanently deletes the account, sessions, connections and chats.", remove)
		}},
	}}
}

func (m adminMenu) roleChoices(user models.User, label string, roles contracts.Roles) command.Output {
	menu := command.Output{Heading: "Change role · " + label}
	warning := "The new role applies immediately to all sessions."
	if user.ID == m.info.UserID {
		warning = "You will lose administrator access."
	}
	for _, role := range roles {
		if role.ID == user.RoleID {
			continue
		}
		name := components.TerminalLine(role.Name)
		menu.Choices = append(menu.Choices, command.Choice{Label: name, Select: func() command.Output {
			save := m.saveChanges(func(ctx context.Context) (tea.Msg, error) {
				input := contracts.UserRole{RoleID: role.ID}
				err := m.chats.menu.client.ChangeRole(ctx, m.chats.session.Token, user.ID, input)
				return adminChanged{screen: m.chats, status: "Role changed."}, err
			})
			return command.Confirm("Change role to "+name+"?", label, warning, "Change", save)
		}})
	}
	if len(menu.Choices) == 0 {
		menu.Lines = []string{"No other roles available."}
	}
	return menu
}

func (m adminMenu) sessionChoices(ctx context.Context, userID int64, userLabel string) (command.Output, error) {
	client, token := m.chats.menu.client, m.chats.session.Token
	sessions, err := client.ListSessions(ctx, token, userID)
	if err != nil {
		return command.Output{}, err
	}
	var menu command.Output
	if len(sessions) == 0 {
		menu.Lines = []string{"No sessions."}
	}
	for _, session := range sessions {
		current := session.ID == m.info.SessionID
		label := fmt.Sprintf("#%d · expires %s", session.ID, session.ExpiresAt.Local().Format("2006-01-02 15:04 MST"))
		if current {
			label += " (current)"
		}
		menu.Choices = append(menu.Choices, command.Choice{Label: label, Select: func() command.Output {
			revoke := m.saveChanges(func(ctx context.Context) (tea.Msg, error) {
				err := client.RevokeSession(ctx, token, session.ID)
				return adminChanged{screen: m.chats, status: "Session revoked.", logout: current}, err
			})
			return command.Confirm("Revoke session?", label, userLabel+" will be signed out of this session.", "Revoke", revoke)
		}})
	}
	return menu, nil
}

func (m adminMenu) addProviderCommand() command.Command {
	return command.Command{
		Name: "add-provider", Description: "Add an API provider for all users.",
		Open: func(command.Catalog) command.Output {
			return m.loadChoices("Choose API protocol", m.protocolChoices)
		},
	}
}

func (m adminMenu) protocolChoices(ctx context.Context) (command.Output, error) {
	protocols, err := m.chats.menu.client.ListProtocols(ctx, m.chats.session.Token)
	if err != nil {
		return command.Output{}, err
	}
	var menu command.Output
	if len(protocols) == 0 {
		menu.Lines = []string{"No protocols available."}
	}
	for _, protocol := range protocols {
		menu.Choices = append(menu.Choices, command.Choice{Label: components.TerminalLine(protocol.Name), Select: func() command.Output {
			return m.providerForm(protocol)
		}})
	}
	return menu, nil
}

func (m adminMenu) providerForm(protocol models.Protocol) command.Output {
	settings := contracts.ProviderSettings{ProtocolID: protocol.ID}
	form := &command.Form{
		Fields: func() []huh.Field {
			return []huh.Field{
				huh.NewInput().Title("Provider name").Prompt(theme.PromptIndent).Value(&settings.Name).
					Validate(components.FieldValidator(validations.ProviderName)),
				huh.NewInput().Title("Base URL").Prompt(theme.PromptIndent).Value(&settings.BaseURL).
					Validate(components.FieldValidator(validations.ProviderURL)),
			}
		},
		Submit: func() command.Output {
			return m.saveChanges(func(ctx context.Context) (tea.Msg, error) {
				err := m.chats.menu.client.CreateProvider(ctx, m.chats.session.Token, settings)
				return adminChanged{screen: m.chats, status: "Provider added."}, err
			})
		},
	}
	return command.Output{
		Heading: "Add provider · " + components.TerminalLine(protocol.Name),
		Lines:   []string{"This provider will be available to all users."},
		Form:    form,
	}
}
