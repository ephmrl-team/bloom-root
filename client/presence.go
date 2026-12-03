package client

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/gorilla/websocket"
)

type PresenceUpdateEvent struct {
	Type       string     `json:"type"`
	ChatID     int        `json:"chat_id"`
	UserID     string     `json:"user_id"`
	Online     bool       `json:"online"`
	LastSeenAt *time.Time `json:"last_seen_at"`
}

type chatPresence struct {
	Online     bool
	LastSeenAt *time.Time
}

func (c *BloomClient) OpenChat(chatID int) error {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("presence", "open chat failed", "chat_id", chatID, "error", err)
		return err
	}

	if chatID <= 0 {
		logger.Warn("presence", "open chat failed", "reason", "invalid chat id", "chat_id", chatID)
		return fmt.Errorf("%w: chat id must be positive", domain.ErrInvalidChat)
	}

	c.activeChatMu.Lock()
	defer c.activeChatMu.Unlock()

	c.activeChatID = chatID

	if err := c.sendChatEvent("chat.open", chatID); err != nil {
		logger.Error("presence", "open chat event failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("presence", "chat open requested", "chat_id", chatID)

	return nil
}

func (c *BloomClient) CloseChat(chatID int) error {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("presence", "close chat failed", "chat_id", chatID, "error", err)
		return err
	}

	if chatID <= 0 {
		logger.Warn("presence", "close chat failed", "reason", "invalid chat id", "chat_id", chatID)
		return fmt.Errorf("%w: chat id must be positive", domain.ErrInvalidChat)
	}

	c.activeChatMu.Lock()
	defer c.activeChatMu.Unlock()

	if c.activeChatID == chatID {
		c.activeChatID = 0
	}

	if err := c.sendChatEvent("chat.close", chatID); err != nil {
		logger.Error("presence", "close chat event failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("presence", "chat close requested", "chat_id", chatID)

	return nil
}

func (c *BloomClient) sendChatEvent(eventType string, chatID int) error {
	event := struct {
		Type   string `json:"type"`
		ChatID int    `json:"chat_id"`
	}{
		Type:   eventType,
		ChatID: chatID,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	c.wsConnMu.Lock()
	conn := c.wsConn
	c.wsConnMu.Unlock()

	if conn == nil {
		logger.Warn("websocket", "chat event deferred", "type", eventType, "chat_id", chatID, "reason", "not connected")
		return nil
	}

	c.wsWriteMu.Lock()
	defer c.wsWriteMu.Unlock()

	if err := conn.SetWriteDeadline(time.Now().Add(wsWriteWait)); err != nil {
		return err
	}

	if err := conn.WriteMessage(websocket.TextMessage, eventBytes); err != nil {
		return fmt.Errorf("websocket write error: %w", err)
	}

	logger.Info("websocket", "chat event sent", "type", eventType, "chat_id", chatID)

	return nil
}

func (c *BloomClient) restoreActiveChat() {
	c.activeChatMu.Lock()
	defer c.activeChatMu.Unlock()

	if c.activeChatID == 0 {
		return
	}

	if err := c.sendChatEvent("chat.open", c.activeChatID); err != nil {
		logger.Warn("websocket", "active chat restore failed", "chat_id", c.activeChatID, "error", err)
	}
}

func (c *BloomClient) handlePresenceUpdateEvent(event *PresenceUpdateEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "presence.update ignored", "reason", "invalid event")
		return
	}

	c.setChatPresence(event.ChatID, event.Online, event.LastSeenAt)

	logger.Success("websocket", "presence.update applied", "chat_id", event.ChatID, "user_id", event.UserID, "online", event.Online)

	c.notifyChatsUpdated()
}

func (c *BloomClient) setChatPresence(chatID int, online bool, lastSeenAt *time.Time) {
	c.presenceMu.Lock()
	c.presence[chatID] = chatPresence{
		Online:     online,
		LastSeenAt: lastSeenAt,
	}
	c.presenceMu.Unlock()
}

func (c *BloomClient) getChatPresence(chatID int) (chatPresence, bool) {
	c.presenceMu.RLock()
	presence, ok := c.presence[chatID]
	c.presenceMu.RUnlock()

	return presence, ok
}

func (c *BloomClient) clearChatPresence() {
	c.presenceMu.Lock()
	c.presence = make(map[int]chatPresence)
	c.presenceMu.Unlock()
}

func (c *BloomClient) clearActiveChat() {
	c.activeChatMu.Lock()
	c.activeChatID = 0
	c.activeChatMu.Unlock()
}
