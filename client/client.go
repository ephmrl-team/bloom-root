package client

import (
	"context"
	"encoding/json"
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
	mediaClient "github.com/ephmrl-team/bloom-root/api/media"
	messageClient "github.com/ephmrl-team/bloom-root/api/message"
	pushClient "github.com/ephmrl-team/bloom-root/api/push"
	reportClient "github.com/ephmrl-team/bloom-root/api/report"
	userClient "github.com/ephmrl-team/bloom-root/api/user"
	"github.com/ephmrl-team/bloom-root/database"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	authManager "github.com/ephmrl-team/bloom-root/managers/auth"
	chatManager "github.com/ephmrl-team/bloom-root/managers/chat"
	exchangeManager "github.com/ephmrl-team/bloom-root/managers/exchange"
	mediaManager "github.com/ephmrl-team/bloom-root/managers/media"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	reportManager "github.com/ephmrl-team/bloom-root/managers/report"
	userManager "github.com/ephmrl-team/bloom-root/managers/user"
	"github.com/gorilla/websocket"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

type ChatsListener interface {
	OnChatsUpdated(chatsJSON []byte)
}

type UserListener interface {
	OnUserUpdated(userJSON []byte)
}

type MessagesListener interface {
	OnNewMessage(messageJSON []byte)
}

type MessagesSeenListener interface {
	OnMessagesSeen(messagesSeenJSON []byte)
}

type MessagesDeletedListener interface {
	OnMessagesDeleted(messagesDeletedJSON []byte)
}

type LinkPreviewListener interface {
	OnLinkPreviewUpdated(linkPreviewJSON []byte)
}

type TypingListener interface {
	OnTypingUpdated(typingJSON []byte)
}

type ReconnectListener interface {
	OnReconnect()
}

type ConnectionListener interface {
	OnConnected()
	OnDisconnected()
}

type threadReachedState struct {
	top    bool
	bottom bool
}

type BloomClient struct {
	wsURL           string
	apiClient       *api.Client
	dialContext     DialContextFunc
	authManager     *authManager.AuthManager
	exchangeManager *exchangeManager.ExchangeManager
	userManager     *userManager.UserManager
	chatManager     *chatManager.ChatManager
	mediaManager    *mediaManager.MediaManager
	messageManager  *messageManager.MessageManager
	reportManager   *reportManager.ReportManager
	pushClient      *pushClient.PushClient
	credentials     *domain.SavedCredentials
	credentialsMu   sync.RWMutex
	database        *database.Database
	storagePath     string
	encryptionKey   []byte

	exchangeSecretKeys   *identity.SecretKeys
	exchangeUserIdentity *identity.User
	exchangeCancel       context.CancelFunc
	exchangeMu           sync.Mutex

	chatsListener           ChatsListener
	messagesListener        MessagesListener
	messagesSeenListener    MessagesSeenListener
	messagesDeletedListener MessagesDeletedListener
	linkPreviewListener     LinkPreviewListener
	typingListener          TypingListener
	userListener            UserListener
	reconnectListener       ReconnectListener
	backgroundErrorListener BackgroundErrorListener
	listenerMu              sync.RWMutex
	syncCancel              context.CancelFunc
	syncDone                chan struct{}
	syncMu                  sync.Mutex
	blockedSyncMu           sync.Mutex
	blockedSyncRunning      bool
	blockedSyncPending      bool

	wsConnected        bool
	wsMu               sync.Mutex
	wsConn             *websocket.Conn
	wsConnMu           sync.Mutex
	wsWriteMu          sync.Mutex
	wsCancel           context.CancelFunc
	wsDone             chan struct{}
	wsCancelMu         sync.Mutex
	wsHasConnected     bool
	wsGeneration       uint64
	wsNotifyMu         sync.Mutex
	connectionListener ConnectionListener

	activeChatID int
	activeChatMu sync.Mutex
	presence     map[int]chatPresence
	presenceMu   sync.RWMutex

	threadReached   map[int]threadReachedState
	threadReachedMu sync.Mutex

	lastChatsHash    [32]byte
	hasLastChatsHash bool

	sessionMu sync.Mutex

	initMu sync.Mutex

	sendMu       sync.Mutex
	sendInflight map[string]*inflightSend

	linkPreviewMu  sync.Mutex
	linkPreviews   map[int]*linkPreviewEntry
	linkPreviewGen uint64
}

type Option func(*clientOptions)

type clientOptions struct {
	dialContext DialContextFunc
}

func WithDialContext(dial DialContextFunc) Option {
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
		dialContext: newDialContext(),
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

	localKey := make([]byte, len(encryptionKey))
	copy(localKey, encryptionKey)

	return &BloomClient{
		wsURL:           wsURL,
		apiClient:       c,
		dialContext:     options.dialContext,
		authManager:     authManager.NewAuthManager(ac),
		exchangeManager: exchangeManager.NewExchangeManager(ec),
		userManager:     userManager.NewUserManager(uc),
		chatManager:     chatManager.NewChatManager(cc),
		mediaManager:    mediaManager.NewMediaManager(mdc),
		messageManager:  messageManager.NewMessageManager(mc),
		reportManager:   reportManager.NewReportManager(rc),
		pushClient:      pc,
		storagePath:     storagePath,
		encryptionKey:   localKey,
		presence:        make(map[int]chatPresence),
		threadReached:   make(map[int]threadReachedState),
		sendInflight:    make(map[string]*inflightSend),
	}
}

func (c *BloomClient) Initialize() error {
	c.initMu.Lock()
	defer c.initMu.Unlock()

	if c.database != nil {
		return nil
	}

	if err := logger.Init(c.storagePath, c.encryptionKey); err != nil {
		fmt.Println("failed to initialize logger:", err)
	}

	logger.Info("client", "initializing")

	dbKey := make([]byte, len(c.encryptionKey))
	copy(dbKey, c.encryptionKey)
	db, err := database.NewDatabase(dbKey, c.storagePath)
	if err != nil {
		logger.Error("client", "database open failed", "error", err)
		return err
	}

	logger.Success("client", "database opened")

	if err := db.DeleteExpiredPendingSends(time.Now().UTC().Add(-pendingSendRetention)); err != nil {
		logger.Error("client", "expired pending sends cleanup failed", "error", err)
		_ = db.Close()
		return fmt.Errorf("failed to delete expired pending sends: %w", err)
	}

	logger.Info("client", "expired pending sends cleaned")

	creds, err := c.loadCredentials()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			logger.Info("client", "no saved session")
			c.database = db
			logger.Success("client", "initialized without session")
			return nil
		}
		logger.Error("client", "credentials load failed", "error", err)
		_ = db.Close()
		return fmt.Errorf("failed to load credentials: %w", err)
	}

	c.database = db
	c.SetToken(creds.Token)

	var user domain.User
	if err := json.Unmarshal(creds.UserJSON, &user); err != nil {
		logger.Warn("client", "saved user decode failed", "error", err)
	} else if err := c.database.SaveUser(&user); err != nil {
		logger.Warn("client", "saved user save failed", "user_id", user.ID, "error", err)
	}

	c.startWebSocket(context.Background(), c.wsURL)

	logger.Success("client", "initialized", "user_id", creds.UserID)

	return nil
}

func (c *BloomClient) Close() error {
	c.initMu.Lock()
	defer c.initMu.Unlock()

	logger.Info("client", "closing")

	c.CancelExchange()
	c.cancelAllLinkPreviews()
	c.stopWebSocket()
	c.StopChatsSync()

	db := c.database
	c.database = nil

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
	return filepath.Join(c.storagePath, logger.FileName)
}

func (c *BloomClient) SetToken(token string) {
	c.apiClient.SetToken(token)
}
