package presence

import (
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) RestoreActiveChat() {
	c.activeChatMu.Lock()
	defer c.activeChatMu.Unlock()

	if c.activeChatID == 0 {
		return
	}

	if err := c.runtime.WebSocket.SendChatEvent("chat.open", c.activeChatID); err != nil {
		logger.Warn("websocket", "active chat restore failed", "chat_id", c.activeChatID, "error", err)
	}
}

func (c *PresenceClient) HandlePresenceUpdateEvent(event *core.PresenceUpdateEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "presence.update ignored", "reason", "invalid event")
		return
	}

	c.SetChatPresence(event.ChatID, event.Online, event.LastSeenAt)

	logger.Success("websocket", "presence.update applied", "chat_id", event.ChatID, "user_id", event.UserID, "online", event.Online)

	c.runtime.Chat.NotifyChatsUpdated()
}

func (c *PresenceClient) SetChatPresence(chatID int, online bool, lastSeenAt *time.Time) {
	c.presenceMu.Lock()
	c.presence[chatID] = core.ChatPresence{
		Online:     online,
		LastSeenAt: lastSeenAt,
	}
	c.presenceMu.Unlock()
}

func (c *PresenceClient) GetChatPresence(chatID int) (core.ChatPresence, bool) {
	c.presenceMu.RLock()
	presence, ok := c.presence[chatID]
	c.presenceMu.RUnlock()

	return presence, ok
}

func (c *PresenceClient) ClearChatPresence() {
	c.presenceMu.Lock()
	c.presence = make(map[int]core.ChatPresence)
	c.presenceMu.Unlock()
}

func (c *PresenceClient) ClearActiveChat() {
	c.activeChatMu.Lock()
	c.activeChatID = 0
	c.activeChatMu.Unlock()
}
