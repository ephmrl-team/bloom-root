package core

import "time"

type ChatsListener interface {
	OnChatsUpdated(chatsProto []byte)
}

type UserListener interface {
	OnUserUpdated(userProto []byte)
}

type MessagesListener interface {
	OnNewMessage(messageProto []byte)
}

type MessagesSeenListener interface {
	OnMessagesSeen(messagesSeenProto []byte)
}

type MessagesDeletedListener interface {
	OnMessagesDeleted(messagesDeletedProto []byte)
}

type LinkPreviewListener interface {
	OnLinkPreviewUpdated(linkPreviewProto []byte)
}

type TypingListener interface {
	OnTypingUpdated(typingProto []byte)
}

type RecordingListener interface {
	OnRecordingUpdated(recordingProto []byte)
}

const (
	MediaProgressUpload   = "upload"
	MediaProgressDownload = "download"
)

type MediaProgressEvent struct {
	Type     string
	FileID   string
	Received int64
	Total    int64
}

type MediaProgressListener interface {
	OnMediaProgress(event MediaProgressEvent)
}

type ReconnectListener interface {
	OnReconnect()
}

type ConnectionListener interface {
	OnConnected()
	OnDisconnected()
}

type PresenceUpdateEvent struct {
	Type       string     `json:"type"`
	ChatID     int        `json:"chat_id"`
	UserID     string     `json:"user_id"`
	Online     bool       `json:"online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
}

type TypingUpdateEvent struct {
	Type     string `json:"type"`
	ChatID   int    `json:"chat_id"`
	UserID   string `json:"user_id"`
	IsTyping bool   `json:"is_typing"`
}

type RecordingUpdateEvent struct {
	Type        string `json:"type"`
	ChatID      int    `json:"chat_id"`
	UserID      string `json:"user_id"`
	IsRecording bool   `json:"is_recording"`
}

type ChatPresence struct {
	Online     bool
	LastSeenAt *time.Time
}
