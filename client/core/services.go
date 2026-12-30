package core

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/gorilla/websocket"
)

type SessionService interface {
	GetCredentials() (*domain.SavedCredentials, error)
	LoadCredentials() (*domain.SavedCredentials, error)
	LoadMediaCredentials() (*domain.SavedCredentials, error)
	SaveCredentials(creds *domain.SavedCredentials) error
	UpdateCredentialsUser(userProto []byte) error
	UpdateCredentialsUserJSON(userJSON []byte) error
	ClearCredentials()
	DecodeStoredUser(userJSON []byte) (*domain.User, error)
}

type UserService interface {
	UpdateUser(userProto []byte)
	GetOrFetchUserModel(ctx context.Context, userID string) (*domain.User, error)
	BlockedUserSet() map[string]struct{}
	ApplyUserBlockState(user *domain.User)
	RefreshBlockedUsers()
}

type ChatService interface {
	GetChatContext(ctx context.Context, chatID int, userID string) (*domain.ChatWithKeys, error)
	NotifyChatsUpdated()
	NotifyChatsUpdatedLocal()
	ApplyChatMuteState(state *domain.ChatMuteState)
	ApplyChatPinState(state *domain.ChatPinState)
	ApplyChatWallpaperState(state *domain.ChatWallpaperState)
	ApplyGlobalWallpaperState(state *domain.ChatWallpaperState)
	StartChatsSync()
	StopChatsSync()
	ResetChatsCache()
	GetChatRecipient(chat *domain.Chat, memberID string) (*domain.User, error)
	GetChatOtherMember(chat *domain.Chat, memberID string) *domain.User
}

type MessageService interface {
	SendMessageProto(token *CancelToken, chatID, replyToID int, content, clientMessageID string) ([]byte, error)
	NotifyNewMessage(messageProto []byte)
	NotifyMessagesSeen(messagesSeenProto []byte)
	ApplyMessageDeletedEvent(event *domain.MessageDeletedEvent)
	SyncMessageDeletionsContext(ctx context.Context, chatID int) error
	ResetThreadReached()
}

type MediaService interface {
	UploadMediaWithCredentials(ctx context.Context, creds *domain.SavedCredentials, input *domain.MediaUploadInput) (*domain.MediaAttachment, error)
	UploadMediaWithResult(ctx context.Context, creds *domain.SavedCredentials, input *domain.MediaUploadInput) (*domain.MediaUploadResult, error)
	StoreMediaKeysFromContent(content []byte)
	StoreMediaKeysFromMessage(message *domain.Message)
	StoreMediaKeysFromMessages(messages []domain.Message)
}

type PreviewService interface {
	PrepareMessageContent(chatID int, content string) string
	CancelLinkPreviewState(chatID int) *domain.LinkPreviewState
	CancelAllLinkPreviews()
}

type ExchangeService interface {
	CancelExchange()
}

type PresenceService interface {
	GetChatPresence(chatID int) (ChatPresence, bool)
	SetChatPresence(chatID int, online bool, lastSeenAt *time.Time)
	ClearActiveChat()
	ClearChatPresence()
	RestoreActiveChat()
	HandlePresenceUpdateEvent(event *PresenceUpdateEvent)
	HandleTypingUpdateEvent(event *TypingUpdateEvent)
	HandleRecordingUpdateEvent(event *RecordingUpdateEvent)
}

type WebSocketService interface {
	StartWebSocket(ctx context.Context, wsURL string)
	StopWebSocket()
	WebsocketDialer() *websocket.Dialer
	SendChatEvent(eventType string, chatID int) error
}
