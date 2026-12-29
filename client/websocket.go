package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/gorilla/websocket"
	"github.com/slipe-fun/skid-v4/pkg/identity"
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

func (c *BloomClient) startWebSocket(ctx context.Context, wsURL string) {
	c.startWebSocketSession(ctx, wsURL, true)
}

func (c *BloomClient) ReconnectWebSocket() {
	logger.Info("websocket", "websocket reconnect requested")
	c.startWebSocketSession(context.Background(), c.wsURL, false)
}

func (c *BloomClient) startWebSocketSession(ctx context.Context, wsURL string, resetHistory bool) {
	creds, err := c.getCredentials()
	if err != nil || creds.Token == "" {
		logger.Warn("websocket", "websocket not started", "reason", "no token")
		return
	}

	logger.Info("websocket", "websocket starting", "endpoint", strings.Split(wsURL, "?")[0])

	wsCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	c.wsCancelMu.Lock()
	c.wsMu.Lock()
	c.wsGeneration++
	generation := c.wsGeneration
	c.wsConnected = false
	if resetHistory {
		c.wsHasConnected = false
	}
	c.wsMu.Unlock()
	if c.wsCancel != nil {
		c.wsCancel()
	}
	c.wsCancel = cancel
	c.wsDone = done
	c.wsCancelMu.Unlock()

	c.applyConnectionState(generation, false)

	go func() {
		defer close(done)
		defer cancel()
		defer c.recoverBackground("websocket")
		c.runWebSocketLoop(wsCtx, wsURL, generation)
	}()
}

func (c *BloomClient) runWebSocketLoop(ctx context.Context, wsURL string, generation uint64) {
	retryDelay := wsRetryMin
	firstAttempt := true

	for {
		waitDelay := time.Duration(0)
		if !firstAttempt {
			waitDelay = retryDelay
			if !waitForWebSocketRetry(ctx, waitDelay) {
				return
			}
			retryDelay = nextWebSocketRetryDelay(waitDelay)
		}
		firstAttempt = false

		if !c.isCurrentGeneration(generation) {
			return
		}

		creds, err := c.getCredentials()
		if err != nil || creds.Token == "" {
			logger.Warn("websocket", "websocket stopped", "reason", "no token")
			return
		}
		if !c.isCurrentGeneration(generation) {
			return
		}

		logger.Info("websocket", "websocket connecting", "backoff", waitDelay)
		result := c.runWebSocketAttempt(ctx, fmt.Sprintf("%s?token=%s", wsURL, creds.Token), generation)

		if ctx.Err() != nil || !c.isCurrentGeneration(generation) {
			return
		}

		if result.connected && result.duration >= wsStableConnection {
			retryDelay = wsRetryMin
		}

		attemptErr := result.err
		if attemptErr == nil {
			attemptErr = fmt.Errorf("websocket attempt ended")
		}
		logger.Warn("websocket", "websocket connection failed", "error", attemptErr, "backoff", retryDelay)
	}
}

func (c *BloomClient) runWebSocketAttempt(ctx context.Context, url string, generation uint64) (result webSocketAttemptResult) {
	startedAt := time.Now()
	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("websocket panic: %v", r)
			c.reportBackgroundError(err)
			result.err = err
		}
		result.duration = time.Since(startedAt)
	}()

	result.connected, result.err = c.connectAndListen(ctx, url, generation)
	return result
}

func waitForWebSocketRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextWebSocketRetryDelay(current time.Duration) time.Duration {
	if current >= wsRetryMax {
		return wsRetryMax
	}
	next := current * 2
	if next > wsRetryMax {
		return wsRetryMax
	}
	return next
}

func (c *BloomClient) stopWebSocket() {
	logger.Info("websocket", "websocket stopping")

	c.wsCancelMu.Lock()
	cancel := c.wsCancel
	done := c.wsDone
	c.wsCancel = nil
	c.wsDone = nil

	c.wsMu.Lock()
	c.wsGeneration++
	stopGeneration := c.wsGeneration
	c.wsConnected = false
	c.wsMu.Unlock()
	c.wsCancelMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}

	c.wsMu.Lock()
	if c.wsGeneration == stopGeneration {
		c.wsConnected = false
		c.wsHasConnected = false
	}
	c.wsMu.Unlock()

	c.clearActiveChat()
	c.clearChatPresence()

	logger.Info("websocket", "websocket stopped")
}

func (c *BloomClient) websocketDialer() *websocket.Dialer {
	dialer := *websocket.DefaultDialer
	dialer.NetDialContext = c.dialContext
	return &dialer
}

func (c *BloomClient) connectAndListen(ctx context.Context, url string, generation uint64) (connected bool, err error) {
	endpoint := strings.Split(url, "?")[0]

	if !c.isCurrentGeneration(generation) {
		return false, context.Canceled
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, wsDialTimeout)
	conn, _, err := c.websocketDialer().DialContext(dialCtx, url, nil)
	dialCancel()
	if err != nil {
		logger.Warn("websocket", "websocket dial failed", "endpoint", endpoint, "error", err)
		return false, fmt.Errorf("websocket dial error: %w", err)
	}
	defer conn.Close()

	if !c.isCurrentGeneration(generation) {
		return false, context.Canceled
	}

	c.wsConnMu.Lock()
	c.wsMu.Lock()
	current := c.wsGeneration == generation
	if current {
		c.wsConn = conn
	}
	c.wsMu.Unlock()
	c.wsConnMu.Unlock()
	if !current {
		return false, context.Canceled
	}

	defer func() {
		c.wsConnMu.Lock()
		if c.wsConn == conn {
			c.wsConn = nil
		}
		c.wsConnMu.Unlock()
	}()

	_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	defaultPingHandler := conn.PingHandler()
	conn.SetPingHandler(func(appData string) error {
		_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
		return defaultPingHandler(appData)
	})

	done := make(chan struct{})
	defer close(done)

	go func() {
		defer c.recoverBackground("websocket-close-watcher")

		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				c.reportBackgroundError(fmt.Errorf("websocket-ping panic: %v", r))
				_ = conn.Close()
			}
		}()

		ticker := time.NewTicker(wsPingPeriod)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteWait)); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}()

	c.restoreActiveChat()

	stateDirty := false
	defer func() {
		if !stateDirty {
			return
		}
		logger.Info("websocket", "websocket disconnected", "endpoint", endpoint)
		c.applyConnectionState(generation, false)
	}()

	stateDirty = true
	connected = true
	reconnected, applied := c.applyConnectionState(generation, true)
	if !applied {
		connected = false
		stateDirty = false
		return false, context.Canceled
	}
	if reconnected {
		logger.Info("websocket", "websocket reconnected", "endpoint", endpoint)
	} else {
		logger.Success("websocket", "websocket connected", "endpoint", endpoint)
	}

	for {
		select {
		case <-ctx.Done():
			return connected, ctx.Err()
		default:
			_, message, err := conn.ReadMessage()
			if err != nil {
				logger.Warn("websocket", "websocket read failed", "endpoint", endpoint, "error", err)
				return connected, fmt.Errorf("websocket read error: %w", err)
			}

			_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))

			var event WsEvent
			if err := json.Unmarshal(message, &event); err != nil {
				logger.Warn("websocket", "event unmarshal failed", "endpoint", endpoint, "error", err)
				continue
			}

			switch event.Type {
			case "chat.new":
				logger.Info("websocket", "chat.new received", "endpoint", endpoint)

				var event ChatNewEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.new unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleNewChatEvent(&event)
			case "message.new":
				logger.Info("websocket", "message.new received", "endpoint", endpoint)

				var event MessageNewEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.new unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleNewMessageEvent(&event)
			case "message.seen":
				logger.Info("websocket", "message.seen received", "endpoint", endpoint)

				var event MessageSeenEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.seen unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleMessageSeenEvent(&event)
			case "message.deleted":
				logger.Info("websocket", "message.deleted received", "endpoint", endpoint)

				var event domain.MessageDeletedEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.deleted unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleMessageDeletedEvent(&event)
			case "chat.mute":
				logger.Info("websocket", "chat.mute received", "endpoint", endpoint)

				var event ChatMuteEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.mute unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatMuteEvent(&event)
			case "chat.pin":
				logger.Info("websocket", "chat.pin received", "endpoint", endpoint)

				var event ChatPinEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.pin unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatPinEvent(&event)
			case "user.block":
				logger.Info("websocket", "user.block received", "endpoint", endpoint)

				var event UserBlockEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "user.block unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleUserBlockEvent(&event)
			case "chat.deleted":
				logger.Info("websocket", "chat.deleted received", "endpoint", endpoint)

				var event ChatDeletedEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.deleted unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatDeletedEvent(&event)
			case "presence.update":
				logger.Info("websocket", "presence.update received", "endpoint", endpoint)

				var event PresenceUpdateEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "presence.update unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handlePresenceUpdateEvent(&event)
			case "typing.update":
				logger.Info("websocket", "typing.update received", "endpoint", endpoint)

				var event TypingUpdateEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "typing.update unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleTypingUpdateEvent(&event)
			}
		}
	}
}

func (c *BloomClient) isCurrentGeneration(generation uint64) bool {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()

	return c.wsGeneration == generation
}

func (c *BloomClient) applyConnectionState(generation uint64, connected bool) (reconnected bool, applied bool) {
	c.wsNotifyMu.Lock()
	defer c.wsNotifyMu.Unlock()

	c.wsMu.Lock()
	if c.wsGeneration != generation {
		c.wsMu.Unlock()
		return false, false
	}
	if connected {
		reconnected = c.wsHasConnected
		c.wsConnected = true
		c.wsHasConnected = true
	} else {
		c.wsConnected = false
	}
	c.wsMu.Unlock()

	c.notifyConnectionState(connected)
	if connected && reconnected {
		c.notifyReconnect()
	}
	return reconnected, true
}

func (c *BloomClient) IsWebSocketConnected() bool {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()

	return c.wsConnected
}

func (c *BloomClient) notifyConnectionState(connected bool) {
	c.listenerMu.RLock()
	connectionListener := c.connectionListener
	c.listenerMu.RUnlock()

	if connectionListener == nil {
		return
	}

	if connected {
		connectionListener.OnConnected()
		return
	}

	connectionListener.OnDisconnected()
}

func (c *BloomClient) RegisterConnectionListener(listener ConnectionListener) {
	c.listenerMu.Lock()
	c.connectionListener = listener
	c.listenerMu.Unlock()

	logger.Info("websocket", "connection listener registered")
}

func (c *BloomClient) UnregisterConnectionListener() {
	c.listenerMu.Lock()
	c.connectionListener = nil
	c.listenerMu.Unlock()

	logger.Info("websocket", "connection listener unregistered")
}

func (c *BloomClient) notifyReconnect() {
	c.listenerMu.RLock()
	reconnectListener := c.reconnectListener
	c.listenerMu.RUnlock()

	if reconnectListener != nil {
		reconnectListener.OnReconnect()
	}
}

func (c *BloomClient) RegisterReconnectListener(listener ReconnectListener) {
	c.listenerMu.Lock()
	c.reconnectListener = listener
	c.listenerMu.Unlock()

	logger.Info("websocket", "reconnect listener registered")
}

func (c *BloomClient) UnregisterReconnectListener() {
	c.listenerMu.Lock()
	c.reconnectListener = nil
	c.listenerMu.Unlock()

	logger.Info("websocket", "reconnect listener unregistered")
}

func (c *BloomClient) handleNewChatEvent(chatEvent *ChatNewEvent) {
	if chatEvent == nil {
		logger.Warn("websocket", "chat.new ignored", "reason", "nil event")
		return
	}

	chat := chatEvent.Chat

	logger.Info("websocket", "chat.new handling", "chat_id", chat.ID, "chat_type", chatEvent.ChatType)

	if chat.Handshake == nil && chatEvent.Handshake != nil {
		chat.Handshake = chatEvent.Handshake
	}

	creds, err := c.loadCredentials()
	if err != nil {
		logger.Error("websocket", "chat.new credentials load failed", "chat_id", chat.ID, "error", err)
		return
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("websocket", "chat.new identity conversion failed", "chat_id", chat.ID, "error", err)
		return
	}

	if existing, err := c.database.GetChat(chat.ID, creds.UserID); err == nil && existing != nil && len(existing.ChatKey) > 0 {
		if recipient := getChatOtherMember(&chat, creds.UserID); recipient != nil {
			if err := c.database.SaveUser(recipient); err != nil {
				logger.Error("websocket", "chat.new recipient save failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			}
		}
		logger.Info("websocket", "chat.new already exists", "chat_id", chat.ID)
		c.notifyChatsUpdated()
		return
	}

	chatType := chatEvent.ChatType

	switch chatType {
	case "private":
		recipient, err := getChatRecipient(&chat, creds.UserID)
		if err != nil {
			logger.Error("websocket", "chat.new recipient lookup failed", "chat_id", chat.ID, "error", err)
			return
		}

		recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
		if err != nil {
			logger.Error("websocket", "chat.new recipient identity conversion failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			return
		}

		handshakePayload, err := mappers.DecodeHandshake(chat.Handshake)
		if err != nil {
			logger.Error("websocket", "chat.new handshake decode failed", "chat_id", chat.ID, "error", err)
			return
		}

		secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
		if err != nil {
			logger.Error("websocket", "chat.new secret keys unmap failed", "chat_id", chat.ID, "error", err)
			return
		}
		defer secretKeys.Wipe()

		chatKey, syncKey, err := identity.FinalizeKeyExchange(handshakePayload, userIdentity, secretKeys, recipientIdentity, nil, true)
		if err != nil {
			chatKey, syncKey, err = identity.FinalizeKeyExchange(handshakePayload, recipientIdentity, nil, userIdentity, secretKeys, false)
			if err != nil {
				logger.Error("websocket", "chat.new key exchange failed", "chat_id", chat.ID, "error", err)
				return
			}
		}

		err = c.database.SaveChat(chat, chatKey, syncKey)
		if err != nil {
			logger.Error("websocket", "chat.new save failed", "chat_id", chat.ID, "error", err)
			return
		}

		if err := c.database.SaveUser(recipient); err != nil {
			logger.Error("websocket", "chat.new recipient save failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
		}
	case "group":
		if chat.Members != nil && len(*chat.Members) > 0 {
			if err := c.database.SaveUsers(*chat.Members); err != nil {
				logger.Error("websocket", "chat.new group members save failed", "chat_id", chat.ID, "count", len(*chat.Members), "error", err)
			}
		}
		logger.Info("websocket", "group chat ignored", "chat_id", chat.ID)
		c.notifyChatsUpdated()
		return
	default:
		logger.Warn("websocket", "chat.new unsupported type", "chat_id", chat.ID, "chat_type", chatType)
		return
	}

	logger.Success("websocket", "chat.new applied", "chat_id", chat.ID, "chat_type", chatType)
	c.notifyChatsUpdated()
}

func (c *BloomClient) handleNewMessageEvent(messageEvent *MessageNewEvent) {
	if messageEvent == nil || messageEvent.RawMessageWithReply == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "nil event")
		return
	}

	if existing, err := c.database.GetMessage(messageEvent.ID); err != nil {
		logger.Error("websocket", "message.new lookup failed", "message_id", messageEvent.ID, "error", err)
		return
	} else if existing != nil {
		logger.Info("websocket", "message.new already exists", "message_id", messageEvent.ID)
		return
	}

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("websocket", "message.new credentials load failed", "message_id", messageEvent.ID, "error", err)
		return
	}

	chat, err := c.getChatContext(context.Background(), messageEvent.ChatID, creds.UserID)
	if err != nil {
		logger.Error("websocket", "message.new chat load failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}
	if chat == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "chat not found", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID)
		return
	}

	recipient, err := getChatRecipient(&domain.Chat{
		RawChat: chat.RawChat,
	}, creds.UserID)
	if err != nil {
		logger.Error("websocket", "message.new recipient lookup failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		logger.Error("websocket", "message.new recipient identity conversion failed", "message_id", messageEvent.ID, "user_id", recipient.ID, "error", err)
		return
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("websocket", "message.new identity conversion failed", "message_id", messageEvent.ID, "error", err)
		return
	}

	decryptedMessage, err := c.messageManager.DecryptMessage(messageEvent.RawMessageWithReply, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
	if err != nil {
		logger.Error("websocket", "message.new decryption failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}
	if decryptedMessage == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "decrypted message is nil", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID)
		return
	}

	var replyToMessage *domain.MessageWithDecryptedData
	if messageEvent.ReplyTo != nil {
		decryptedReply, err := c.messageManager.DecryptMessage(&domain.RawMessageWithReply{
			RawMessage: *messageEvent.ReplyTo,
		}, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
		if err != nil || decryptedReply == nil {
			logger.Warn("websocket", "message.new reply decryption failed", "message_id", messageEvent.ID, "reply_id", messageEvent.ReplyTo.ID, "error", err)
			messageEvent.RawMessageWithReply.ReplyTo = nil
			messageEvent.RawMessageWithReply.ReplyToMessage = nil
		} else {
			replyToMessage = &domain.MessageWithDecryptedData{
				RawMessageWithReply: domain.RawMessageWithReply{
					RawMessage: *messageEvent.ReplyTo,
				},
				Message: *decryptedReply,
			}
		}
	}

	msg := domain.Message{
		MessageWithDecryptedData: domain.MessageWithDecryptedData{
			RawMessageWithReply: *messageEvent.RawMessageWithReply,
			Message:             *decryptedMessage,
		},
		ReplyToMessage: replyToMessage,
	}

	c.storeMediaKeysFromMessage(&msg)

	err = c.database.SaveMessage(&msg)
	if err != nil {
		logger.Error("websocket", "message.new save failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		return
	}

	if msg.AuthorID == creds.UserID {
		if err := c.database.AdvanceChatReadState(msg.ChatID, msg.ID, time.Now(), 0); err != nil {
			logger.Warn("websocket", "message.new read state advance failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		}
	} else if msg.ID > chat.LastReadMessageID {
		unreadCount := chat.UnreadCount + 1
		if localUnread, err := c.database.CountUnreadMessages(msg.ChatID, creds.UserID, chat.LastReadMessageID); err == nil && localUnread > unreadCount {
			unreadCount = localUnread
		}
		if err := c.database.SetChatUnreadCount(msg.ChatID, unreadCount); err != nil {
			logger.Warn("websocket", "message.new unread save failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		}
	}

	decryptedWithReply := mappers.MapDomainMessageToDecrypted(&msg)
	messageProto, err := protocol.Marshal(mappers.MapDecryptedMessageWithReplyToProto(&decryptedWithReply))
	if err != nil {
		logger.Error("websocket", "message.new marshal failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	messagesListener := c.messagesListener
	c.listenerMu.RUnlock()

	if messagesListener != nil {
		messagesListener.OnNewMessage(messageProto)
	}

	logger.Success("websocket", "message.new applied", "message_id", msg.ID, "chat_id", msg.ChatID, "author_id", msg.AuthorID)

	c.notifyChatsUpdated()
}

func (c *BloomClient) handleMessageDeletedEvent(event *domain.MessageDeletedEvent) {
	if event == nil || event.ChatID == 0 || len(event.MessageIDs) == 0 {
		logger.Warn("websocket", "message.deleted ignored", "reason", "invalid event")
		return
	}

	c.applyMessageDeletedEvent(event)
}

func (c *BloomClient) handleMessageSeenEvent(messageSeenEvent *MessageSeenEvent) {
	if messageSeenEvent == nil || messageSeenEvent.ChatID == 0 || len(messageSeenEvent.Messages) == 0 {
		logger.Warn("websocket", "message.seen ignored", "reason", "invalid event")
		return
	}

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("websocket", "message.seen credentials load failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		return
	}

	if messageSeenEvent.UserID == creds.UserID {
		unreadCount := 0
		if chat, err := c.database.GetChat(messageSeenEvent.ChatID, creds.UserID); err == nil && chat != nil {
			unreadCount = chat.UnreadCount - len(messageSeenEvent.Messages)
		}

		localUnread, err := c.database.CountUnreadMessages(messageSeenEvent.ChatID, creds.UserID, messageSeenEvent.LastReadMessageID)
		if err != nil {
			logger.Warn("websocket", "message.seen unread recount failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		} else {
			unreadCount = localUnread
		}

		if err := c.database.AdvanceChatReadState(messageSeenEvent.ChatID, messageSeenEvent.LastReadMessageID, messageSeenEvent.SeenAt, unreadCount); err != nil {
			logger.Error("websocket", "message.seen read state update failed", "chat_id", messageSeenEvent.ChatID, "last_read_message_id", messageSeenEvent.LastReadMessageID, "error", err)
			return
		}
	} else {
		// The peer read our messages: remember it locally so the receipts survive a reload,
		// because the server does not replay message.seen events in message history.
		if err := c.database.AdvanceChatPeerReadState(messageSeenEvent.ChatID, messageSeenEvent.LastReadMessageID, messageSeenEvent.SeenAt); err != nil {
			logger.Warn("websocket", "message.seen peer read state update failed", "chat_id", messageSeenEvent.ChatID, "last_read_message_id", messageSeenEvent.LastReadMessageID, "error", err)
		}
	}

	messagesSeenProto, err := protocol.Marshal(mappers.MapMarkMessagesSeenResponseToProto(&domain.MarkMessagesSeenResponse{
		Type:              messageSeenEvent.Type,
		UserID:            messageSeenEvent.UserID,
		ChatID:            messageSeenEvent.ChatID,
		SeenAt:            messageSeenEvent.SeenAt,
		LastReadMessageID: messageSeenEvent.LastReadMessageID,
		Messages:          messageSeenEvent.Messages,
	}))
	if err != nil {
		logger.Error("websocket", "message.seen marshal failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	messagesSeenListener := c.messagesSeenListener
	c.listenerMu.RUnlock()

	if messagesSeenListener != nil {
		messagesSeenListener.OnMessagesSeen(messagesSeenProto)
	}

	logger.Success("websocket", "message.seen applied", "chat_id", messageSeenEvent.ChatID, "user_id", messageSeenEvent.UserID, "count", len(messageSeenEvent.Messages), "last_read_message_id", messageSeenEvent.LastReadMessageID)

	c.notifyChatsUpdated()
}

func (c *BloomClient) handleChatMuteEvent(chatMuteEvent *ChatMuteEvent) {
	if chatMuteEvent == nil || chatMuteEvent.ChatID == 0 {
		logger.Warn("websocket", "chat.mute ignored", "reason", "invalid event")
		return
	}

	c.applyChatMuteState(&domain.ChatMuteState{
		ChatID:  chatMuteEvent.ChatID,
		IsMuted: chatMuteEvent.IsMuted,
	})

	logger.Success("websocket", "chat.mute applied", "chat_id", chatMuteEvent.ChatID, "is_muted", chatMuteEvent.IsMuted)
}

func (c *BloomClient) handleChatPinEvent(chatPinEvent *ChatPinEvent) {
	if chatPinEvent == nil || chatPinEvent.ChatID == 0 {
		logger.Warn("websocket", "chat.pin ignored", "reason", "invalid event")
		return
	}

	c.applyChatPinState(&domain.ChatPinState{
		ChatID:   chatPinEvent.ChatID,
		IsPinned: chatPinEvent.IsPinned,
	})

	logger.Success("websocket", "chat.pin applied", "chat_id", chatPinEvent.ChatID, "is_pinned", chatPinEvent.IsPinned)
}

func (c *BloomClient) handleUserBlockEvent(event *UserBlockEvent) {
	if event == nil || event.UserID == "" {
		logger.Warn("websocket", "user.block ignored", "reason", "invalid event")
		return
	}

	if event.IsBlocked {
		if err := c.database.SetUserBlocked(event.UserID); err != nil {
			logger.Warn("websocket", "blocked user save failed", "user_id", event.UserID, "error", err)
			return
		}
	} else {
		if err := c.database.DeleteUserBlocked(event.UserID); err != nil {
			logger.Warn("websocket", "blocked user delete failed", "user_id", event.UserID, "error", err)
			return
		}
	}

	logger.Success("websocket", "user.block applied", "user_id", event.UserID, "is_blocked", event.IsBlocked)

	c.notifyChatsUpdated()
}

func (c *BloomClient) handleChatDeletedEvent(event *ChatDeletedEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "chat.deleted ignored", "reason", "invalid event")
		return
	}

	if err := c.database.DeleteChatForSelf(event.ChatID); err != nil {
		logger.Warn("websocket", "chat delete failed", "chat_id", event.ChatID, "error", err)
		return
	}

	logger.Success("websocket", "chat.deleted applied", "chat_id", event.ChatID)

	c.notifyChatsUpdated()
}
