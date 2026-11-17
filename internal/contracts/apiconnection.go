package contracts

import "github.com/SaricLuka/stelis/internal/models"

// ConnectionSettings selects a catalog provider and optionally changes its API key.
type ConnectionSettings struct {
	Name       string  `json:"name" validate:"connectionname" doc:"Nonblank connection name. Surrounding whitespace is trimmed."`
	ProviderID int64   `json:"providerId" validate:"gt=0" doc:"Required positive ID from the provider catalog."`
	Token      *string `json:"token,omitempty" validate:"omitempty,apitoken" writeOnly:"true" doc:"Optional API key. On update, omission or null preserves the key for the same provider; an empty string removes it. Changing providers clears the old key unless a new one is supplied."`
	Password   string  `json:"password,omitempty" validate:"omitempty,password" writeOnly:"true" doc:"Your account password, required when supplying a nonempty API key. Used to verify ownership and derive the encryption key; never stored."`
}

// Connections is the response body for list, get, create, and update operations.
type Connections []models.Connection

// Providers is the provider catalog response body.
type Providers []models.Provider

// Protocols is the supported API protocol catalog response.
type Protocols []models.Protocol
