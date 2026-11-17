package contracts

import "github.com/SaricLuka/stelis/internal/models"

// UserRole selects an existing application role.
type UserRole struct {
	RoleID int64 `json:"roleId" validate:"gt=0" doc:"Required positive ID from the role catalog."`
}

// ProviderSettings adds a provider to the catalog, without changing existing entries.
type ProviderSettings struct {
	Name       string `json:"name" validate:"providername" doc:"Nonblank provider name, containing no null characters. Must be unique."`
	BaseURL    string `json:"baseUrl" validate:"providerurl" doc:"Absolute HTTP or HTTPS base URL with a host, without credentials, query parameters, or a fragment."`
	ProtocolID int64  `json:"protocolId" validate:"gt=0" doc:"Required positive protocol ID from GET /api-protocols."`
}

type Roles []models.Role

// Users and Sessions contain public account and session metadata only.
type Users []models.User

type Sessions []models.Session
