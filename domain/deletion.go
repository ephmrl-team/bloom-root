package domain

import "time"

type MessageDeletion struct {
	ID          int       `json:"id"`
	ChatID      int       `json:"chat_id"`
	MessageID   int       `json:"message_id"`
	ForEveryone bool      `json:"for_everyone"`
	DeletedAt   time.Time `json:"deleted_at"`
}

type MessageDeletions struct {
	Deletions []*MessageDeletion `json:"deletions"`
	LastID    int                `json:"last_id"`
}

type DeleteMessageRequest struct {
	Scope string `json:"scope,omitempty"`
}

type MessageDeletedEvent struct {
	Type        string    `json:"type"`
	ID          int       `json:"id"`
	ChatID      int       `json:"chat_id"`
	MessageIDs  []int     `json:"message_ids"`
	ForEveryone bool      `json:"for_everyone"`
	DeletedAt   time.Time `json:"deleted_at"`
}

type DeleteChatRequest struct {
	Scope string `json:"scope,omitempty"`
}

type ChatDeletedEvent struct {
	Type        string    `json:"type"`
	ChatID      int       `json:"chat_id"`
	ForEveryone bool      `json:"for_everyone"`
	DeletedAt   time.Time `json:"deleted_at"`
}
