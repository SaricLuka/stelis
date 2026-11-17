package provider

import (
	"context"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

// Protocol adapts a provider's API format to shared chat and model contracts.
// Providers select a protocol through their catalog protocol name.
type Protocol interface {
	Reply(context.Context, apiconnection.RuntimeConnection, string, []models.Message) (string, error)
	Models(context.Context, apiconnection.RuntimeConnection) (contracts.AIModels, error)
}

// OpenAI-compatible and Anthropic text requests share this message shape.
type textMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func textMessages(history []models.Message) []textMessage {
	messages := make([]textMessage, 0, len(history))
	for _, message := range history {
		messages = append(messages, textMessage{Role: message.Role, Content: message.Content})
	}
	return messages
}
