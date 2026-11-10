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

type Provider struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	BaseURL   string    `json:"baseUrl"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
