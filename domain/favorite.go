package domain

import "time"

const (
	FavoriteSchemaVersion     = 1
	FavoriteVersion           = "bloom:favorite:v1"
	MaxFavoriteCiphertextSize = 192 << 10
	DefaultFavoritesPageSize  = 50
	MaxFavoritesPageSize      = 100
)

type Favorite struct {
	ID                   string    `db:"id" json:"id"`
	SourceMessageID      int       `db:"source_message_id" json:"source_message_id"`
	SourceChatID         int       `db:"source_chat_id" json:"source_chat_id"`
	Version              string    `db:"version" json:"version"`
	MessageCiphertext    string    `db:"message_ciphertext" json:"message_ciphertext"`
	MessageNonce         string    `db:"message_nonce" json:"message_nonce"`
	MessageSalt          string    `db:"message_salt" json:"message_salt"`
	MessageKeyCiphertext string    `db:"message_key_ciphertext" json:"message_key_ciphertext"`
	MessageKeyNonce      string    `db:"message_key_nonce" json:"message_key_nonce"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}

type FavoriteList struct {
	Favorites []Favorite `json:"favorites"`
	HasMore   bool       `json:"has_more"`
}

type FavoriteSnapshot struct {
	FavoriteID    string          `json:"favorite_id,omitempty"`
	CreatedAt     time.Time       `json:"created_at,omitempty"`
	SchemaVersion int             `json:"schema_version"`
	SavedAt       time.Time       `json:"saved_at"`
	Source        FavoriteSource  `json:"source"`
	Author        FavoriteProfile `json:"author"`
	Chat          FavoriteChat    `json:"chat"`
	Message       FavoriteMessage `json:"message"`
	ReplyTo       *FavoriteReply  `json:"reply_to,omitempty"`
}

type FavoriteSource struct {
	MessageID       int       `json:"message_id"`
	ChatID          int       `json:"chat_id"`
	AuthorID        string    `json:"author_id"`
	ClientMessageID string    `json:"client_message_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	Timestamp       int64     `json:"timestamp"`
}

type FavoriteProfile struct {
	ID              string  `json:"id"`
	Username        string  `json:"username,omitempty"`
	DisplayName     *string `json:"display_name,omitempty"`
	Avatar          *string `json:"avatar,omitempty"`
	AvatarThumbhash *string `json:"avatar_thumbhash,omitempty"`
}

type FavoriteChat struct {
	ID           int              `json:"id"`
	Type         string           `json:"type,omitempty"`
	Title        string           `json:"title,omitempty"`
	Peer         *FavoriteProfile `json:"peer,omitempty"`
	MembersCount int              `json:"members_count,omitempty"`
}

type FavoriteMessage struct {
	ID              int               `json:"id"`
	ChatID          int               `json:"chat_id"`
	AuthorID        string            `json:"author_id"`
	Timestamp       int64             `json:"timestamp"`
	CreatedAt       time.Time         `json:"created_at"`
	ThreadRootID    *int              `json:"thread_root_id,omitempty"`
	Thread          *ThreadInfo       `json:"thread,omitempty"`
	ClientMessageID string            `json:"client_message_id,omitempty"`
	Content         string            `json:"content"`
	Attachments     []MediaAttachment `json:"attachments,omitempty"`
	Preview         *LinkPreview      `json:"preview,omitempty"`
	Envelope        *MediaEnvelope    `json:"envelope,omitempty"`
}

type FavoriteReply struct {
	Message FavoriteMessage `json:"message"`
	Author  FavoriteProfile `json:"author"`
}
