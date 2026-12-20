package domain

import "time"

type Draft struct {
	ChatID    int       `json:"chat_id"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
