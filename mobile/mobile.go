package mobile

import (
	"time"

	"github.com/ephmrl-team/bloom-root/client"
	"github.com/ephmrl-team/bloom-root/client/chat"
	"github.com/ephmrl-team/bloom-root/client/core"
)

type CancelToken struct {
	inner *core.CancelToken
}

func NewCancelToken() *CancelToken {
	return &CancelToken{inner: core.NewCancelToken()}
}

func (t *CancelToken) Cancel() {
	if t != nil && t.inner != nil {
		t.inner.Cancel()
	}
}

func tokenOf(token *CancelToken) *core.CancelToken {
	if token == nil || token.inner == nil {
		return core.NewCancelToken()
	}
	return token.inner
}

type RegisterResult struct {
	UserProto      []byte
	RawRecoveryKey string
}

type LoginResult struct {
	UserProto []byte
}

type EditRequest struct {
	Username       string
	HasUsername    bool
	DisplayName    string
	HasDisplayName bool
	Description    string
	HasDescription bool
}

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

type MediaProgressListener interface {
	OnMediaProgress(kind string, fileID string, received int64, total int64)
}

type ReconnectListener interface {
	OnReconnect()
}

type ConnectionListener interface {
	OnConnected()
	OnDisconnected()
}

type BackgroundErrorListener interface {
	OnBackgroundError(errorProto []byte)
}

type chatsListenerAdapter struct{ l ChatsListener }

func (a chatsListenerAdapter) OnChatsUpdated(v []byte) { a.l.OnChatsUpdated(v) }

type userListenerAdapter struct{ l UserListener }

func (a userListenerAdapter) OnUserUpdated(v []byte) { a.l.OnUserUpdated(v) }

type messagesListenerAdapter struct{ l MessagesListener }

func (a messagesListenerAdapter) OnNewMessage(v []byte) { a.l.OnNewMessage(v) }

type messagesSeenListenerAdapter struct{ l MessagesSeenListener }

func (a messagesSeenListenerAdapter) OnMessagesSeen(v []byte) { a.l.OnMessagesSeen(v) }

type messagesDeletedListenerAdapter struct{ l MessagesDeletedListener }

func (a messagesDeletedListenerAdapter) OnMessagesDeleted(v []byte) { a.l.OnMessagesDeleted(v) }

type linkPreviewListenerAdapter struct{ l LinkPreviewListener }

func (a linkPreviewListenerAdapter) OnLinkPreviewUpdated(v []byte) { a.l.OnLinkPreviewUpdated(v) }

type typingListenerAdapter struct{ l TypingListener }

func (a typingListenerAdapter) OnTypingUpdated(v []byte) { a.l.OnTypingUpdated(v) }

type recordingListenerAdapter struct{ l RecordingListener }

func (a recordingListenerAdapter) OnRecordingUpdated(v []byte) { a.l.OnRecordingUpdated(v) }

type mediaProgressListenerAdapter struct{ l MediaProgressListener }

func (a mediaProgressListenerAdapter) OnMediaProgress(e core.MediaProgressEvent) {
	a.l.OnMediaProgress(e.Type, e.FileID, e.Received, e.Total)
}

type reconnectListenerAdapter struct{ l ReconnectListener }

func (a reconnectListenerAdapter) OnReconnect() { a.l.OnReconnect() }

type connectionListenerAdapter struct{ l ConnectionListener }

func (a connectionListenerAdapter) OnConnected()    { a.l.OnConnected() }
func (a connectionListenerAdapter) OnDisconnected() { a.l.OnDisconnected() }

type backgroundErrorListenerAdapter struct{ l BackgroundErrorListener }

func (a backgroundErrorListenerAdapter) OnBackgroundError(v []byte) { a.l.OnBackgroundError(v) }

type MobileClient struct {
	inner *client.BloomClient
}

func NewMobileClient(baseURL, wsURL, storagePath string, encryptionKey []byte) *MobileClient {
	return &MobileClient{inner: client.NewClient(baseURL, wsURL, storagePath, encryptionKey)}
}

func Version() string { return client.Version() }

func (c *MobileClient) Initialize() error            { return c.inner.Initialize() }
func (c *MobileClient) Close() error                 { return c.inner.Close() }
func (c *MobileClient) LogFilePath() string          { return c.inner.LogFilePath() }
func (c *MobileClient) SetToken(token string)        { c.inner.SetToken(token) }
func (c *MobileClient) FreeMemory()                  { c.inner.FreeMemory() }
func (c *MobileClient) MemoryUsage() ([]byte, error) { return c.inner.MemoryUsage() }

func (c *MobileClient) RegisterBackgroundErrorListener(l BackgroundErrorListener) {
	if l == nil {
		c.inner.UnregisterBackgroundErrorListener()
		return
	}
	c.inner.RegisterBackgroundErrorListener(backgroundErrorListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterBackgroundErrorListener() {
	c.inner.UnregisterBackgroundErrorListener()
}

// Auth
func (c *MobileClient) Register(token *CancelToken) (*RegisterResult, error) {
	r, err := c.inner.Auth.Register(tokenOf(token))
	if err != nil {
		return nil, err
	}
	return &RegisterResult{UserProto: r.UserProto, RawRecoveryKey: r.RawRecoveryKey}, nil
}

func (c *MobileClient) Login(token *CancelToken, rawRecoveryKey string) (*LoginResult, error) {
	r, err := c.inner.Auth.Login(tokenOf(token), rawRecoveryKey)
	if err != nil {
		return nil, err
	}
	return &LoginResult{UserProto: r.UserProto}, nil
}

func (c *MobileClient) RestoreSession() (*LoginResult, error) {
	r, err := c.inner.Auth.RestoreSession()
	if err != nil {
		return nil, err
	}
	return &LoginResult{UserProto: r.UserProto}, nil
}

func (c *MobileClient) RotateRecoveryKey(token *CancelToken) ([]byte, error) {
	return c.inner.Session.RotateRecoveryKey(tokenOf(token))
}
func (c *MobileClient) ClearCredentials() { c.inner.Session.ClearCredentials() }
func (c *MobileClient) UpdateCredentialsUser(userProto []byte) error {
	return c.inner.Session.UpdateCredentialsUser(userProto)
}
func (c *MobileClient) UpdateCredentialsUserJSON(userJSON []byte) error {
	return c.inner.Session.UpdateCredentialsUserJSON(userJSON)
}

// Users
func (c *MobileClient) GetMe(token *CancelToken) ([]byte, error) {
	return c.inner.User.GetMe(tokenOf(token))
}
func (c *MobileClient) GetOrFetchMe(token *CancelToken) ([]byte, error) {
	return c.inner.User.GetOrFetchMe(tokenOf(token))
}
func (c *MobileClient) GetUser(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.User.GetUser(tokenOf(token), userID)
}
func (c *MobileClient) GetOrFetchUser(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.User.GetOrFetchUser(tokenOf(token), userID)
}
func (c *MobileClient) GetUserByUsername(token *CancelToken, username string) ([]byte, error) {
	return c.inner.User.GetUserByUsername(tokenOf(token), username)
}
func (c *MobileClient) SearchUsers(token *CancelToken, query string) ([]byte, error) {
	return c.inner.User.SearchUsers(tokenOf(token), query)
}
func (c *MobileClient) BlockUser(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.User.BlockUser(tokenOf(token), userID)
}
func (c *MobileClient) UnblockUser(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.User.UnblockUser(tokenOf(token), userID)
}
func (c *MobileClient) IsUserBlocked(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.User.IsUserBlocked(tokenOf(token), userID)
}
func (c *MobileClient) GetBlockedUsers(token *CancelToken) ([]byte, error) {
	return c.inner.User.GetBlockedUsers(tokenOf(token))
}
func (c *MobileClient) DeleteAccount(token *CancelToken) error {
	return c.inner.User.DeleteAccount(tokenOf(token))
}
func (c *MobileClient) EditUser(token *CancelToken, req *EditRequest) ([]byte, error) {
	if req == nil {
		req = &EditRequest{}
	}
	return c.inner.User.EditUser(tokenOf(token), &client.EditRequest{
		Username:       req.Username,
		HasUsername:    req.HasUsername,
		DisplayName:    req.DisplayName,
		HasDisplayName: req.HasDisplayName,
		Description:    req.Description,
		HasDescription: req.HasDescription,
	})
}
func (c *MobileClient) UploadAvatar(token *CancelToken, data []byte, contentType string) ([]byte, error) {
	return c.inner.User.UploadAvatar(tokenOf(token), data, contentType)
}
func (c *MobileClient) UploadAvatarWithThumbhash(token *CancelToken, data []byte, contentType, thumbhash string) ([]byte, error) {
	return c.inner.User.UploadAvatarWithThumbhash(tokenOf(token), data, contentType, thumbhash)
}
func (c *MobileClient) DeleteAvatar(token *CancelToken) ([]byte, error) {
	return c.inner.User.DeleteAvatar(tokenOf(token))
}
func (c *MobileClient) RegisterUserListener(l UserListener) {
	if l == nil {
		c.inner.User.UnregisterUserListener()
		return
	}
	c.inner.User.RegisterUserListener(userListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterUserListener() { c.inner.User.UnregisterUserListener() }

// Chats
func (c *MobileClient) GetChats(token *CancelToken) ([]byte, error) {
	return c.inner.Chat.GetChats(tokenOf(token))
}
func (c *MobileClient) GetLocalChats() ([]byte, error) { return c.inner.Chat.GetLocalChats() }
func (c *MobileClient) CreateChat(token *CancelToken, userID string) ([]byte, error) {
	return c.inner.Chat.CreateChat(tokenOf(token), &chat.CreateChatRequest{UserID: userID})
}
func (c *MobileClient) DeleteChat(token *CancelToken, chatID int, scope string) ([]byte, error) {
	return c.inner.Chat.DeleteChat(tokenOf(token), chatID, scope)
}
func (c *MobileClient) MuteChat(token *CancelToken, chatID int) ([]byte, error) {
	return c.inner.Chat.MuteChat(tokenOf(token), chatID)
}
func (c *MobileClient) UnmuteChat(token *CancelToken, chatID int) ([]byte, error) {
	return c.inner.Chat.UnmuteChat(tokenOf(token), chatID)
}
func (c *MobileClient) PinChat(token *CancelToken, chatID int) ([]byte, error) {
	return c.inner.Chat.PinChat(tokenOf(token), chatID)
}
func (c *MobileClient) UnpinChat(token *CancelToken, chatID int) ([]byte, error) {
	return c.inner.Chat.UnpinChat(tokenOf(token), chatID)
}
func (c *MobileClient) SetChatWallpaper(token *CancelToken, chatID int, scope, imagePath string) ([]byte, error) {
	return c.inner.Chat.SetChatWallpaper(tokenOf(token), chatID, scope, imagePath)
}
func (c *MobileClient) DeleteChatWallpaper(token *CancelToken, chatID int, scope string) ([]byte, error) {
	return c.inner.Chat.DeleteChatWallpaper(tokenOf(token), chatID, scope)
}
func (c *MobileClient) SetGlobalWallpaper(token *CancelToken, imagePath string) ([]byte, error) {
	return c.inner.User.SetGlobalWallpaper(tokenOf(token), imagePath)
}
func (c *MobileClient) DeleteGlobalWallpaper(token *CancelToken) ([]byte, error) {
	return c.inner.User.DeleteGlobalWallpaper(tokenOf(token))
}
func (c *MobileClient) GetGlobalWallpaper(token *CancelToken) ([]byte, error) {
	return c.inner.User.GetGlobalWallpaper(tokenOf(token))
}
func (c *MobileClient) StartChatsSync() { c.inner.Chat.StartChatsSync() }
func (c *MobileClient) StopChatsSync()  { c.inner.Chat.StopChatsSync() }
func (c *MobileClient) RegisterChatsListener(l ChatsListener) {
	if l == nil {
		c.inner.Chat.UnregisterChatsListener()
		return
	}
	c.inner.Chat.RegisterChatsListener(chatsListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterChatsListener()            { c.inner.Chat.UnregisterChatsListener() }
func (c *MobileClient) GetDraft(chatID int) ([]byte, error) { return c.inner.Chat.GetDraft(chatID) }
func (c *MobileClient) SaveDraft(chatID int, content string) ([]byte, error) {
	return c.inner.Chat.SaveDraft(chatID, content)
}
func (c *MobileClient) DeleteDraft(chatID int) ([]byte, error) {
	return c.inner.Chat.DeleteDraft(chatID)
}

// Messages
func (c *MobileClient) LoadMessagesProto(token *CancelToken, sourceType string, chatID, beforeID int) ([]byte, error) {
	return c.inner.Message.LoadMessagesProto(tokenOf(token), sourceType, chatID, beforeID)
}
func (c *MobileClient) SyncMessagesProto(token *CancelToken, chatID, afterID int) ([]byte, error) {
	return c.inner.Message.SyncMessagesProto(tokenOf(token), chatID, afterID)
}
func (c *MobileClient) LoadThreadMessages(token *CancelToken, chatID, messageID, beforeID, afterID, count int) ([]byte, error) {
	return c.inner.Message.LoadThreadMessages(tokenOf(token), chatID, messageID, beforeID, afterID, count)
}
func (c *MobileClient) SendMessageProto(token *CancelToken, chatID, replyToID int, content, clientMessageID string) ([]byte, error) {
	return c.inner.Message.SendMessageProto(tokenOf(token), chatID, replyToID, content, clientMessageID)
}
func (c *MobileClient) MarkMessagesSeenProto(token *CancelToken, chatID int, messageIDsProto []byte) ([]byte, error) {
	return c.inner.Message.MarkMessagesSeenProto(tokenOf(token), chatID, messageIDsProto)
}
func (c *MobileClient) DeleteMessage(token *CancelToken, messageID int, scope string) ([]byte, error) {
	return c.inner.Message.DeleteMessage(tokenOf(token), messageID, scope)
}
func (c *MobileClient) SyncMessageDeletions(token *CancelToken, chatID int) error {
	return c.inner.Message.SyncMessageDeletions(tokenOf(token), chatID)
}
func (c *MobileClient) GetUnsentMessages(chatID int) ([]byte, error) {
	return c.inner.Message.GetUnsentMessages(chatID)
}
func (c *MobileClient) DeleteUnsentMessage(id int64) ([]byte, error) {
	return c.inner.Message.DeleteUnsentMessage(id)
}
func (c *MobileClient) ResendUnsentMessage(token *CancelToken, id int64) ([]byte, error) {
	return c.inner.Message.ResendUnsentMessage(tokenOf(token), id)
}
func (c *MobileClient) ResendUnsentMessages(token *CancelToken, chatID int) ([]byte, error) {
	return c.inner.Message.ResendUnsentMessages(tokenOf(token), chatID)
}
func (c *MobileClient) RegisterMessagesListener(l MessagesListener) {
	if l == nil {
		c.inner.Message.UnregisterMessagesListener()
		return
	}
	c.inner.Message.RegisterMessagesListener(messagesListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterMessagesListener() { c.inner.Message.UnregisterMessagesListener() }
func (c *MobileClient) RegisterMessagesSeenListener(l MessagesSeenListener) {
	if l == nil {
		c.inner.Message.UnregisterMessagesSeenListener()
		return
	}
	c.inner.Message.RegisterMessagesSeenListener(messagesSeenListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterMessagesSeenListener() {
	c.inner.Message.UnregisterMessagesSeenListener()
}
func (c *MobileClient) RegisterMessagesDeletedListener(l MessagesDeletedListener) {
	if l == nil {
		c.inner.Message.UnregisterMessagesDeletedListener()
		return
	}
	c.inner.Message.RegisterMessagesDeletedListener(messagesDeletedListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterMessagesDeletedListener() {
	c.inner.Message.UnregisterMessagesDeletedListener()
}

// Media
func (c *MobileClient) UploadMediaProto(token *CancelToken, inputProto []byte) ([]byte, error) {
	return c.inner.Media.UploadMediaProto(tokenOf(token), inputProto)
}
func (c *MobileClient) DownloadMediaProto(token *CancelToken, attachmentProto []byte, destinationPath string) ([]byte, error) {
	return c.inner.Media.DownloadMediaProto(tokenOf(token), attachmentProto, destinationPath)
}
func (c *MobileClient) DeleteMediaAttachmentProto(token *CancelToken, attachmentProto []byte) ([]byte, error) {
	return c.inner.Media.DeleteMediaAttachmentProto(tokenOf(token), attachmentProto)
}
func (c *MobileClient) DeleteMediaFile(token *CancelToken, uploadID int64) ([]byte, error) {
	return c.inner.Media.DeleteMediaFile(tokenOf(token), uploadID)
}
func (c *MobileClient) GetMediaQuota(token *CancelToken) ([]byte, error) {
	return c.inner.Media.GetMediaQuota(tokenOf(token))
}
func (c *MobileClient) ListMediaFiles(token *CancelToken, limit int, beforeID int64) ([]byte, error) {
	return c.inner.Media.ListMediaFiles(tokenOf(token), limit, beforeID)
}
func (c *MobileClient) SendMessageWithAttachmentsProto(token *CancelToken, chatID, replyToID int, caption string, attachmentsProto []byte, clientMessageID string) ([]byte, error) {
	return c.inner.Media.SendMessageWithAttachmentsProto(tokenOf(token), chatID, replyToID, caption, attachmentsProto, clientMessageID)
}
func (c *MobileClient) RegisterProgressListener(l MediaProgressListener) {
	if l == nil {
		c.inner.Media.UnregisterProgressListener()
		return
	}
	c.inner.Media.RegisterProgressListener(mediaProgressListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterProgressListener() { c.inner.Media.UnregisterProgressListener() }

// Presence
func (c *MobileClient) OpenChat(chatID int) error    { return c.inner.Presence.OpenChat(chatID) }
func (c *MobileClient) CloseChat(chatID int) error   { return c.inner.Presence.CloseChat(chatID) }
func (c *MobileClient) StartTyping(chatID int) error { return c.inner.Presence.StartTyping(chatID) }
func (c *MobileClient) StopTyping(chatID int) error  { return c.inner.Presence.StopTyping(chatID) }
func (c *MobileClient) StartRecording(chatID int) error {
	return c.inner.Presence.StartRecording(chatID)
}
func (c *MobileClient) StopRecording(chatID int) error { return c.inner.Presence.StopRecording(chatID) }
func (c *MobileClient) RegisterTypingListener(l TypingListener) {
	if l == nil {
		c.inner.Presence.UnregisterTypingListener()
		return
	}
	c.inner.Presence.RegisterTypingListener(typingListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterTypingListener() { c.inner.Presence.UnregisterTypingListener() }
func (c *MobileClient) RegisterRecordingListener(l RecordingListener) {
	if l == nil {
		c.inner.Presence.UnregisterRecordingListener()
		return
	}
	c.inner.Presence.RegisterRecordingListener(recordingListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterRecordingListener() { c.inner.Presence.UnregisterRecordingListener() }

// Preview
func (c *MobileClient) UpdateLinkPreview(chatID int, url string) ([]byte, error) {
	return c.inner.Preview.UpdateLinkPreview(chatID, url)
}
func (c *MobileClient) GetLinkPreview(chatID int) ([]byte, error) {
	return c.inner.Preview.GetLinkPreview(chatID)
}
func (c *MobileClient) CancelLinkPreview(chatID int) ([]byte, error) {
	return c.inner.Preview.CancelLinkPreview(chatID)
}
func (c *MobileClient) RegisterLinkPreviewListener(l LinkPreviewListener) {
	if l == nil {
		c.inner.Preview.UnregisterLinkPreviewListener()
		return
	}
	c.inner.Preview.RegisterLinkPreviewListener(linkPreviewListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterLinkPreviewListener() {
	c.inner.Preview.UnregisterLinkPreviewListener()
}

// Push
func (c *MobileClient) RegisterPushToken(token *CancelToken, tokenValue, environment string) ([]byte, error) {
	return c.inner.Push.RegisterPushToken(tokenOf(token), tokenValue, environment)
}
func (c *MobileClient) UnregisterPushToken(token *CancelToken, tokenValue string) ([]byte, error) {
	return c.inner.Push.UnregisterPushToken(tokenOf(token), tokenValue)
}

// Report
func (c *MobileClient) ReportUserReason(token *CancelToken, userID, reason string) ([]byte, error) {
	return c.inner.Report.ReportUserReason(tokenOf(token), userID, reason)
}

// Favorites
func (c *MobileClient) AddFavorite(token *CancelToken, messageID int) ([]byte, error) {
	return c.inner.Favorite.AddFavorite(tokenOf(token), messageID)
}
func (c *MobileClient) DeleteFavorite(token *CancelToken, favoriteID string) ([]byte, error) {
	return c.inner.Favorite.DeleteFavorite(tokenOf(token), favoriteID)
}
func (c *MobileClient) RemoveFavoriteByMessage(token *CancelToken, messageID int) ([]byte, error) {
	return c.inner.Favorite.RemoveFavoriteByMessage(tokenOf(token), messageID)
}
func (c *MobileClient) ListFavorites(token *CancelToken, beforeCreatedAtUnix int64, beforeID string, limit int) ([]byte, error) {
	var beforeCreatedAt *time.Time
	if beforeCreatedAtUnix > 0 {
		value := time.Unix(beforeCreatedAtUnix, 0).UTC()
		beforeCreatedAt = &value
	}
	return c.inner.Favorite.ListFavorites(tokenOf(token), beforeCreatedAt, beforeID, limit)
}
func (c *MobileClient) SyncFavorites(token *CancelToken) ([]byte, error) {
	return c.inner.Favorite.SyncFavorites(tokenOf(token))
}
func (c *MobileClient) IsFavorite(messageID int) (bool, error) {
	return c.inner.Favorite.IsFavorite(messageID)
}

// Exchange
func (c *MobileClient) StartExchangeSession(token *CancelToken, exchangeType string) ([]byte, error) {
	return c.inner.Exchange.StartExchangeSession(tokenOf(token), exchangeType)
}
func (c *MobileClient) Exchange(token *CancelToken, exchangeType, roomID, fingerprint string) (string, error) {
	return c.inner.Exchange.Exchange(tokenOf(token), exchangeType, roomID, fingerprint)
}
func (c *MobileClient) GenerateExchangeFingerprint() string {
	return c.inner.Exchange.GenerateExchangeFingerprint()
}
func (c *MobileClient) CancelExchange() {
	c.inner.Exchange.CancelExchange()
}

// WebSocket
func (c *MobileClient) IsWebSocketConnected() bool { return c.inner.WebSocket.IsWebSocketConnected() }
func (c *MobileClient) ReconnectWebSocket()        { c.inner.WebSocket.ReconnectWebSocket() }
func (c *MobileClient) RegisterConnectionListener(l ConnectionListener) {
	if l == nil {
		c.inner.WebSocket.UnregisterConnectionListener()
		return
	}
	c.inner.WebSocket.RegisterConnectionListener(connectionListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterConnectionListener() {
	c.inner.WebSocket.UnregisterConnectionListener()
}
func (c *MobileClient) RegisterReconnectListener(l ReconnectListener) {
	if l == nil {
		c.inner.WebSocket.UnregisterReconnectListener()
		return
	}
	c.inner.WebSocket.RegisterReconnectListener(reconnectListenerAdapter{l: l})
}
func (c *MobileClient) UnregisterReconnectListener() { c.inner.WebSocket.UnregisterReconnectListener() }
