package models

import "time"

type Connection struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"userId"`
	ProviderID     int64     `json:"providerId"`
	Name           string    `json:"name"`
	TokenEncrypted *string   `json:"-"`
	HasToken       bool      `json:"hasToken"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Protocol names match the supported runtime adapters.
const (
	ProtocolOpenAI    = "openai"
	ProtocolAnthropic = "anthropic"
	ProtocolGemini    = "gemini"
)

type Provider struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	BaseURL    string    `json:"baseUrl"`
	ProtocolID int64     `json:"protocolId"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Protocol is an entry in the supported AI API protocol catalog.
type Protocol struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
