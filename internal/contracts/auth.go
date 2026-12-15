// Package contracts defines JSON request and response data shared by the backend and Go frontend.
// HTTP adapters and frontend screens own transport behavior and input normalization.
package contracts

type Credentials struct {
	Username string `json:"username" validate:"username" doc:"Unique username containing 3 to 32 ASCII letters, numbers, underscores, or hyphens."`
	Password string `json:"password" validate:"password" doc:"Required password containing a lowercase letter (a-z), uppercase letter (A-Z), digit (0-9), and special character (punctuation or symbol). At most 72 bytes; surrounding spaces are trimmed and spaces do not count as special characters."`
}

type Token struct {
	SessionToken string `json:"sessionToken"`
}

// SessionInfo identifies the authenticated account and its current access.
type SessionInfo struct {
	UserID    int64  `json:"userId"`
	SessionID int64  `json:"sessionId"`
	Role      string `json:"role"`
}
