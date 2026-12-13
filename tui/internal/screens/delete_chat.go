package screens

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/SaricLuka/stelis/tui/internal/backend"
	"github.com/SaricLuka/stelis/tui/internal/command"
	"github.com/SaricLuka/stelis/tui/internal/components"
)

type chatsDeleted struct {
	screen  *chatsScreen
	removed map[int64]bool
	total   int
	err     error
}

func (s *chatsScreen) selectChatsToDelete() command.Output {
	if s.state == chatsLoading {
		return command.Error("Wait for chats to finish loading.")
	}
	var options []huh.Option[int64]
	for _, item := range s.items.Items() {
		if chat, ok := item.(savedChat); ok {
			// Huh matches toggled options by label, so duplicate titles need distinct IDs.
			label := fmt.Sprintf("Chat #%d", chat.ID)
			if title := components.TerminalLine(chat.Title); title != "" {
				label = fmt.Sprintf("#%d · %s", chat.ID, title)
			}
			options = append(options, huh.NewOption(label, chat.ID))
		}
	}
	if len(options) == 0 {
		return command.Output{Heading: "Delete chats", Lines: []string{"No saved chats to delete."}}
	}
	var ids []int64
	return command.Output{Heading: "Select chats to delete", Form: &command.Form{
		Fields: func() []huh.Field {
			return []huh.Field{components.NewIDMultiSelect(options, &ids)}
		},
		Submit: func() command.Output {
			if len(ids) == 0 {
				return command.Error("Select at least one chat.")
			}
			title := fmt.Sprintf("Delete %d selected chats?", len(ids))
			if len(ids) == 1 {
				title = fmt.Sprintf("Delete chat #%d?", ids[0])
			}
			return command.ConfirmDeletion("Delete chats", title,
				"This permanently deletes all messages in the selected chats.",
				func() command.Output { return s.deleteChats(ids) })
		},
	}}
}

func (s *chatsScreen) deleteChats(ids []int64) command.Output {
	return command.Output{Heading: "Deleting chats…", Saving: true, Load: func(ctx context.Context) command.Output {
		result := chatsDeleted{screen: s, removed: make(map[int64]bool), total: len(ids)}
		for _, id := range ids {
			err := s.menu.client.DeleteChat(ctx, s.session.Token, id)
			if err == nil {
				result.removed[id] = true
				continue
			}
			if errors.Is(err, backend.ErrUnauthorized) || ctx.Err() != nil {
				result.err = err
				break
			}
			if result.err == nil {
				result.err = err
			}
		}
		return command.Output{Result: result}
	}}
}

func (s *chatsScreen) onChatsDeleted(result chatsDeleted) (screen, tea.Cmd) {
	if result.screen != s {
		return s, nil
	}
	cmd := s.applyChatChanges(s.copyPreferences(), result.removed)
	if errors.Is(result.err, backend.ErrUnauthorized) {
		return s.expiredSession(result.err), nil
	}

	count := len(result.removed)
	switch {
	case result.err != nil:
		s.status = fmt.Sprintf("Deleted %d of %d chats (%v).", count, result.total, result.err)
	case count == 1:
		s.status = "Chat deleted."
	default:
		s.status = fmt.Sprintf("Deleted %d chats.", count)
	}
	return s, cmd
}
