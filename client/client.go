package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"

	"github.com/ephmrl-team/bloom-root/api"
	authClient "github.com/ephmrl-team/bloom-root/api/auth"
	chatClient "github.com/ephmrl-team/bloom-root/api/chat"
	exchangeClient "github.com/ephmrl-team/bloom-root/api/exchange"
	favoriteClient "github.com/ephmrl-team/bloom-root/api/favorite"
	mediaClient "github.com/ephmrl-team/bloom-root/api/media"
	messageClient "github.com/ephmrl-team/bloom-root/api/message"
	pushClient "github.com/ephmrl-team/bloom-root/api/push"
	reportClient "github.com/ephmrl-team/bloom-root/api/report"
	userClient "github.com/ephmrl-team/bloom-root/api/user"
	"github.com/ephmrl-team/bloom-root/client/auth"
	"github.com/ephmrl-team/bloom-root/client/chat"
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/client/exchange"
	"github.com/ephmrl-team/bloom-root/client/favorite"
	"github.com/ephmrl-team/bloom-root/client/media"
	"github.com/ephmrl-team/bloom-root/client/message"
	"github.com/ephmrl-team/bloom-root/client/presence"
	"github.com/ephmrl-team/bloom-root/client/preview"
	"github.com/ephmrl-team/bloom-root/client/push"
	"github.com/ephmrl-team/bloom-root/client/report"
	"github.com/ephmrl-team/bloom-root/client/session"
	"github.com/ephmrl-team/bloom-root/client/user"
	"github.com/ephmrl-team/bloom-root/client/websocket"
	"github.com/ephmrl-team/bloom-root/database"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	authManager "github.com/ephmrl-team/bloom-root/managers/auth"
	chatManager "github.com/ephmrl-team/bloom-root/managers/chat"
	exchangeManager "github.com/ephmrl-team/bloom-root/managers/exchange"
	favoriteManager "github.com/ephmrl-team/bloom-root/managers/favorite"
	mediaManager "github.com/ephmrl-team/bloom-root/managers/media"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	reportManager "github.com/ephmrl-team/bloom-root/managers/report"
	userManager "github.com/ephmrl-team/bloom-root/managers/user"
)

type ChatsListener = core.ChatsListener
type UserListener = core.UserListener
type MessagesListener = core.MessagesListener
type MessagesSeenListener = core.MessagesSeenListener
type MessagesDeletedListener = core.MessagesDeletedListener
type LinkPreviewListener = core.LinkPreviewListener
type TypingListener = core.TypingListener
type RecordingListener = core.RecordingListener
type MediaProgressListener = core.MediaProgressListener
type MediaProgressEvent = core.MediaProgressEvent
type ReconnectListener = core.ReconnectListener
type ConnectionListener = core.ConnectionListener
type BackgroundErrorListener = core.BackgroundErrorListener
type PresenceUpdateEvent = core.PresenceUpdateEvent
type TypingUpdateEvent = core.TypingUpdateEvent
type RecordingUpdateEvent = core.RecordingUpdateEvent
type ChatWallpaperEvent = domain.ChatWallpaperEvent
type ChatWallpaper = domain.ChatWallpaper
type ChatWallpaperState = domain.ChatWallpaperState
type EditRequest = user.EditRequest
type RegisterResult = auth.RegisterResult
type LoginResult = auth.LoginResult
type CancelToken = core.CancelToken
type DialContextFunc = core.DialContextFunc

const (
	MediaProgressUpload   = core.MediaProgressUpload
	MediaProgressDownload = core.MediaProgressDownload
)

func NewCancelToken() *CancelToken {
	return core.NewCancelToken()
}

type BloomClient struct {
	runtime *core.Runtime

	Session   *session.SessionClient
	Auth      *auth.AuthClient
	User      *user.UserClient
	Chat      *chat.ChatClient
	Message   *message.MessageClient
	Media     *media.MediaClient
	Preview   *preview.PreviewClient
	Exchange  *exchange.ExchangeClient
	Favorite  *favorite.FavoriteClient
	Presence  *presence.PresenceClient
	Push      *push.PushClient
	Report    *report.ReportClient
	WebSocket *websocket.WebSocketClient

	initMu sync.Mutex
}

type Option func(*clientOptions)

type clientOptions struct {
	dialContext core.DialContextFunc
}

func WithDialContext(dial core.DialContextFunc) Option {
	return func(options *clientOptions) {
		if dial != nil {
			options.dialContext = dial
		}
	}
}

func NewClient(baseURL, wsURL, storagePath string, encryptionKey []byte) *BloomClient {
	return NewClientWithOptions(baseURL, wsURL, storagePath, encryptionKey)
}

func NewClientWithOptions(baseURL, wsURL, storagePath string, encryptionKey []byte, opts ...Option) *BloomClient {
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(16 << 20)

	options := clientOptions{
		dialContext: core.NewDialContext(),
	}
	for _, opt := range opts {
		opt(&options)
	}

	c := api.NewClient(baseURL)
	c.SetDialContext(options.dialContext)

	ac := authClient.NewAuthClient(c)
	ec := exchangeClient.NewExchangeClient(c)
	uc := userClient.NewUserClient(c)
	cc := chatClient.NewChatClient(c)
	mdc := mediaClient.NewMediaClient(c)
	mc := messageClient.NewMessageClient(c)
	pc := pushClient.NewPushClient(c)
	rc := reportClient.NewReportClient(c)
	fc := favoriteClient.NewFavoriteClient(c)

	localKey := make([]byte, len(encryptionKey))
	copy(localKey, encryptionKey)

	runtime := &core.Runtime{
		WSURL:           wsURL,
		APIClient:       c,
		DialContext:     options.dialContext,
		AuthManager:     authManager.NewAuthManager(ac),
		ExchangeManager: exchangeManager.NewExchangeManager(ec),
		UserManager:     userManager.NewUserManager(uc),
		ChatManager:     chatManager.NewChatManager(cc),
		MediaManager:    mediaManager.NewMediaManager(mdc),
		MessageManager:  messageManager.NewMessageManager(mc),
		FavoriteManager: favoriteManager.NewFavoriteManager(fc),
		ReportManager:   reportManager.NewReportManager(rc),
		PushClient:      pc,
		StoragePath:     storagePath,
		EncryptionKey:   localKey,
		Background:      core.NewBackground(),
	}

	sessionApp := session.NewSessionClient(runtime)
	runtime.Session = sessionApp
	authApp := auth.NewAuthClient(runtime)
	userApp := user.NewUserClient(runtime)
	runtime.User = userApp
	chatApp := chat.NewChatClient(runtime)
	runtime.Chat = chatApp
	messageApp := message.NewMessageClient(runtime)
	runtime.Message = messageApp
	mediaApp := media.NewMediaClient(runtime)
	runtime.Media = mediaApp
	previewApp := preview.NewPreviewClient(runtime)
	runtime.Preview = previewApp
	exchangeApp := exchange.NewExchangeClient(runtime)
	runtime.Exchange = exchangeApp
	favoriteApp := favorite.NewFavoriteClient(runtime)
	presenceApp := presence.NewPresenceClient(runtime)
	runtime.Presence = presenceApp
	pushApp := push.NewPushClient(runtime)
	reportApp := report.NewReportClient(runtime)
	wsApp := websocket.NewWebSocketClient(runtime)
	runtime.WebSocket = wsApp

	return &BloomClient{
		runtime:   runtime,
		Session:   sessionApp,
		Auth:      authApp,
		User:      userApp,
		Chat:      chatApp,
		Message:   messageApp,
		Media:     mediaApp,
		Preview:   previewApp,
		Exchange:  exchangeApp,
		Favorite:  favoriteApp,
		Presence:  presenceApp,
		Push:      pushApp,
		Report:    reportApp,
		WebSocket: wsApp,
	}
}

func (c *BloomClient) Initialize() error {
	c.initMu.Lock()
	defer c.initMu.Unlock()

	if c.runtime.Database != nil {
		return nil
	}

	if err := logger.Init(c.runtime.StoragePath, c.runtime.EncryptionKey); err != nil {
		fmt.Println("failed to initialize logger:", err)
	}

	logger.Info("client", "initializing")

	dbKey := make([]byte, len(c.runtime.EncryptionKey))
	copy(dbKey, c.runtime.EncryptionKey)
	db, err := database.NewDatabase(dbKey, c.runtime.StoragePath)
	if err != nil {
		logger.Error("client", "database open failed", "error", err)
		return err
	}

	logger.Success("client", "database opened")

	if err := db.DeleteExpiredPendingSends(time.Now().UTC().Add(-message.PendingSendRetention)); err != nil {
		logger.Error("client", "expired pending sends cleanup failed", "error", err)
		_ = db.Close()
		return fmt.Errorf("failed to delete expired pending sends: %w", err)
	}

	logger.Info("client", "expired pending sends cleaned")

	creds, err := c.Session.LoadCredentials()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			logger.Info("client", "no saved session")
			c.runtime.Database = db
			logger.Success("client", "initialized without session")
			return nil
		}
		logger.Error("client", "credentials load failed", "error", err)
		_ = db.Close()
		return fmt.Errorf("failed to load credentials: %w", err)
	}

	c.runtime.Database = db
	c.SetToken(creds.Token)

	user, err := c.Session.DecodeStoredUser(creds.UserJSON)
	if err != nil {
		logger.Warn("client", "saved user decode failed", "error", err)
	} else if err := c.runtime.Database.SaveUser(user); err != nil {
		logger.Warn("client", "saved user save failed", "user_id", user.ID, "error", err)
	}

	c.WebSocket.StartWebSocket(context.Background(), c.runtime.WSURL)

	logger.Success("client", "initialized", "user_id", creds.UserID)

	return nil
}

func (c *BloomClient) Close() error {
	c.initMu.Lock()
	defer c.initMu.Unlock()

	logger.Info("client", "closing")

	c.Exchange.CancelExchange()
	c.Preview.CancelAllLinkPreviews()
	c.WebSocket.StopWebSocket()
	c.Chat.StopChatsSync()

	db := c.runtime.Database
	c.runtime.Database = nil

	if db != nil {
		if err := db.Close(); err != nil {
			logger.Error("client", "database close failed", "error", err)
			_ = logger.Close()
			return err
		}
	}

	logger.Success("client", "closed")
	_ = logger.Close()

	return nil
}

func (c *BloomClient) LogFilePath() string {
	return filepath.Join(c.runtime.StoragePath, logger.FileName)
}

func (c *BloomClient) SetToken(token string) {
	c.runtime.APIClient.SetToken(token)
}

func (c *BloomClient) FreeMemory() {
	c.runtime.FreeMemory()
}

func (c *BloomClient) MemoryUsage() ([]byte, error) {
	return core.MemoryUsage()
}

func (c *BloomClient) RegisterBackgroundErrorListener(listener BackgroundErrorListener) {
	c.runtime.Background.Register(listener)
}

func (c *BloomClient) UnregisterBackgroundErrorListener() {
	c.runtime.Background.Unregister()
}
