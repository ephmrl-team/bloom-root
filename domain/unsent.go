package domain

import "time"

type UnsentMessage struct {
	ID              int64             `json:"id"`
	ChatID          int               `json:"chat_id"`
	ReplyTo         *int              `json:"reply_to,omitempty"`
	Content         string            `json:"content"`
	Attachments     []MediaAttachment `json:"attachments,omitempty"`
	Preview         *LinkPreview      `json:"preview,omitempty"`
	ClientMessageID string            `json:"client_message_id"`
	Timestamp       int64             `json:"timestamp"`
	CreatedAt       time.Time         `json:"created_at"`
}
