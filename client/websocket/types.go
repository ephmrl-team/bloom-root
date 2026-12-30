package websocket

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
)

const (
	wsDialTimeout      = 10 * time.Second
	wsWriteWait        = 10 * time.Second
	wsPongWait         = 45 * time.Second
	wsPingPeriod       = 20 * time.Second
	wsRetryMin         = time.Second
	wsRetryMax         = 30 * time.Second
	wsStableConnection = 30 * time.Second
)

type WsEvent struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

type ChatNewEvent struct {
	domain.Chat
	Type              string                    `json:"type"`
	ChatType          string                    `json:"chat_type"`
	UserID            string                    `json:"user_id"`
	Role              *string                   `json:"role,omitempty"`
	InvitedBy         *domain.User              `json:"invited_by,omitempty"`
	Handshake         *domain.Handshake         `json:"handshake,omitempty"`
	EncryptedGroupKey *domain.EncryptedGroupKey `json:"encrypted_group_key,omitempty"`
}

type MessageNewEvent struct {
	Type    string             `json:"type"`
	ID      int                `json:"id"`
	UserID  string             `json:"user_id"`
	ReplyTo *domain.RawMessage `json:"reply_to,omitempty"`
	*domain.RawMessageWithReply
}

type MessageSeenEvent struct {
	Type              string    `json:"type"`
	UserID            string    `json:"user_id"`
	ChatID            int       `json:"chat_id"`
	SeenAt            time.Time `json:"seen_at"`
	LastReadMessageID int       `json:"last_read_message_id"`
	Messages          []int     `json:"messages"`
}

type ChatMuteEvent struct {
	Type    string `json:"type"`
	ChatID  int    `json:"chat_id"`
	IsMuted bool   `json:"is_muted"`
}

type ChatPinEvent struct {
	Type     string `json:"type"`
	ChatID   int    `json:"chat_id"`
	IsPinned bool   `json:"is_pinned"`
}

type ChatWallpaperEvent = domain.ChatWallpaperEvent
type UserWallpaperEvent = domain.ChatWallpaperState

type UserBlockEvent struct {
	Type      string `json:"type"`
	UserID    string `json:"user_id"`
	IsBlocked bool   `json:"is_blocked"`
}

type ChatDeletedEvent struct {
	Type   string `json:"type"`
	ChatID int    `json:"chat_id"`
}

type webSocketAttemptResult struct {
	connected bool
	duration  time.Duration
	err       error
}

func (m *MessageNewEvent) UnmarshalJSON(data []byte) error {
	var helper struct {
		Type    string             `json:"type"`
		ID      int                `json:"id"`
		UserID  string             `json:"user_id"`
		ReplyTo *domain.RawMessage `json:"reply_to,omitempty"`
	}

	if err := json.Unmarshal(data, &helper); err != nil {
		return err
	}

	var raw domain.RawMessageWithReply
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	m.Type = helper.Type
	m.ID = helper.ID
	m.UserID = helper.UserID
	m.ReplyTo = helper.ReplyTo
	m.RawMessageWithReply = &raw

	return nil
}
