package domain

import "time"

type EncryptedSyncKey struct {
	CipherText string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
}

type Handshake struct {
	Version             string           `json:"version"`
	ReceiverCipherText  string           `json:"receiver_ciphertext"`
	SenderEphemeralX448 string           `json:"sender_ephemeral_x448"`
	SenderSignature     string           `json:"sender_signature"`
	EncryptedSyncKey    EncryptedSyncKey `json:"encrypted_sync_key"`
}

type EncryptedGroupKey struct {
	Version    string `json:"version"`
	Ciphertext string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
	Salt       string `json:"salt"`
}

type GroupMember struct {
	MemberID          string `json:"recipient_id"`
	InvitedByID       string `json:"invited_by_id"`
	Handshake         `json:"handshake"`
	EncryptedGroupKey `json:"encrypted_group_key"`
}

const (
	WallpaperScopeShared    = "shared"
	WallpaperScopeLocal     = "local"
	WallpaperScopeGlobal    = "global"
	MaxWallpaperPayloadSize = 16 * 1024
)

type ChatWallpaper struct {
	Payload    string                   `json:"payload"`
	Attachment *MediaEnvelopeAttachment `json:"attachment,omitempty"`
}

type ChatWallpaperState struct {
	Type      string     `json:"type,omitempty"`
	ChatID    int        `json:"chat_id"`
	Scope     string     `json:"scope"`
	Payload   string     `json:"payload,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Cleared   bool       `json:"cleared,omitempty"`
}

type ChatWallpaperEvent = ChatWallpaperState

type SetChatWallpaperRequest struct {
	Scope    string `json:"scope"`
	Payload  string `json:"payload"`
	UploadID int64  `json:"upload_id"`
}

type RawChat struct {
	ID         int        `json:"id"`
	Members    *[]User    `json:"members,omitempty"`
	Handshake  *Handshake `json:"handshake,omitempty"`
	Title      string     `json:"title,omitempty"`
	Type       string     `json:"type"`
	CreatedAt  time.Time  `json:"created_at"`
	Online     bool       `json:"online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	IsMuted    bool       `json:"is_muted"`
	IsPinned   bool       `json:"is_pinned"`
	PinnedAt   *time.Time `json:"pinned_at,omitempty"`

	SharedWallpaper *ChatWallpaper `json:"shared_wallpaper,omitempty"`
	LocalWallpaper  *ChatWallpaper `json:"local_wallpaper,omitempty"`
}

type Chat struct {
	RawChat
	EncryptedLastMessage     *RawMessageWithReply `json:"last_message,omitempty"`
	LastMessage              *Message
	EncryptedLastReadMessage *RawMessageWithReply `json:"last_read_message,omitempty"`
	LastReadMessage          *Message
	ReadState                *ChatReadState `json:"read_state,omitempty"`
	PeerReadState            *ChatReadState `json:"peer_read_state,omitempty"`
	UnreadCount              int            `json:"unread_count,omitempty"`
}

type ChatReadState struct {
	LastReadMessageID int        `json:"last_read_message_id"`
	LastReadAt        *time.Time `json:"last_read_at,omitempty"`
}

type ChatMuteState struct {
	ChatID  int  `json:"chat_id"`
	IsMuted bool `json:"is_muted"`
}

const MaxPinnedChats = 10

type ChatPinState struct {
	ChatID   int  `json:"chat_id"`
	IsPinned bool `json:"is_pinned"`
}

type ChatWithKeys struct {
	RawChat
	ChatKey           []byte     `json:"-"`
	SyncKey           []byte     `json:"-"`
	LastMessage       *Message   `json:"last_message,omitempty"`
	LastReadMessage   *Message   `json:"last_read_message,omitempty"`
	LastReadMessageID int        `json:"last_read_message_id,omitempty"`
	LastReadAt        *time.Time `json:"last_read_at,omitempty"`
	UnreadCount       int        `json:"unread_count"`

	PeerLastReadMessageID int        `json:"peer_last_read_message_id,omitempty"`
	PeerLastReadAt        *time.Time `json:"peer_last_read_at,omitempty"`
}

type GroupMemberRequest struct {
	MemberID          string            `json:"member_id"`
	Handshake         Handshake         `json:"handshake"`
	EncryptedGroupKey EncryptedGroupKey `json:"encrypted_group_key"`
}

type CreateChatRequest struct {
	Type string `json:"type"`

	Recipient string     `json:"recipient,omitempty"`
	Handshake *Handshake `json:"handshake,omitempty"`

	Title   string               `json:"title,omitempty"`
	Members []GroupMemberRequest `json:"members,omitempty"`
}
