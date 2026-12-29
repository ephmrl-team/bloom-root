package core

import (
	"github.com/ephmrl-team/bloom-root/api"
	pushClient "github.com/ephmrl-team/bloom-root/api/push"
	"github.com/ephmrl-team/bloom-root/database"
	authManager "github.com/ephmrl-team/bloom-root/managers/auth"
	chatManager "github.com/ephmrl-team/bloom-root/managers/chat"
	exchangeManager "github.com/ephmrl-team/bloom-root/managers/exchange"
	favoriteManager "github.com/ephmrl-team/bloom-root/managers/favorite"
	mediaManager "github.com/ephmrl-team/bloom-root/managers/media"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	reportManager "github.com/ephmrl-team/bloom-root/managers/report"
	userManager "github.com/ephmrl-team/bloom-root/managers/user"
)

type Runtime struct {
	WSURL           string
	APIClient       *api.Client
	DialContext     DialContextFunc
	AuthManager     *authManager.AuthManager
	ExchangeManager *exchangeManager.ExchangeManager
	UserManager     *userManager.UserManager
	ChatManager     *chatManager.ChatManager
	MediaManager    *mediaManager.MediaManager
	MessageManager  *messageManager.MessageManager
	FavoriteManager *favoriteManager.FavoriteManager
	ReportManager   *reportManager.ReportManager
	PushClient      *pushClient.PushClient
	Database        *database.Database
	StoragePath     string
	EncryptionKey   []byte
	Background      *Background

	Session   SessionService
	User      UserService
	Chat      ChatService
	Message   MessageService
	Media     MediaService
	Preview   PreviewService
	Exchange  ExchangeService
	Presence  PresenceService
	WebSocket WebSocketService
}

func (r *Runtime) Recover(component string) {
	r.Background.Recover(component)
}

func (r *Runtime) ReportBackgroundError(err error) {
	r.Background.Report(err)
}
