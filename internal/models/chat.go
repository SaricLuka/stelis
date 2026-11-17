package models

import "time"

type Chat struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"userId"`
	ConnectionID int64     `json:"connectionId"`
	Model        string    `json:"model"`
	Title        string    `json:"title"`
	Revision     int64     `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Message struct {
	ID        int64     `json:"id"`
	ChatID    int64     `json:"chatId"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
