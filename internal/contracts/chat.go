package contracts

import "github.com/SaricLuka/stelis/internal/models"

// ModelUnavailableProblem identifies a requested model missing from the provider's catalog.
const ModelUnavailableProblem = "urn:stelis:problem:model-unavailable"

type ChatTarget struct {
	ConnectionID int64  `json:"connectionId" validate:"gt=0" doc:"Positive ID of your API connection."`
	Model        string `json:"model" validate:"chatmodel" doc:"Provider model identifier, 1–200 ASCII letters, digits, dots, underscores, colons, slashes or hyphens; starts with a letter or digit."`
}

type ChatSettings struct {
	ChatTarget
	Title string `json:"title,omitempty" validate:"chattitle" doc:"Optional title, at most 200 characters; no null characters."`
}

type NewMessage struct {
	Content string      `json:"content" validate:"chatmessage" doc:"Nonblank text with no null characters. The server assigns the user role."`
	Target  *ChatTarget `json:"target,omitempty" doc:"Optional connection and model for this turn. The selected provider receives the saved conversation history."`
}

type Chats []models.Chat
type Messages []models.Message

// AIModel describes a provider model usable for text generation.
type AIModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type AIModels []AIModel
