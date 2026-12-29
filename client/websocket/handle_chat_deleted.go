package websocket

import (
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleChatDeletedEvent(event *ChatDeletedEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "chat.deleted ignored", "reason", "invalid event")
		return
	}

	if err := c.runtime.Database.DeleteChatForSelf(event.ChatID); err != nil {
		logger.Warn("websocket", "chat delete failed", "chat_id", event.ChatID, "error", err)
		return
	}

	logger.Success("websocket", "chat.deleted applied", "chat_id", event.ChatID)

	c.runtime.Chat.NotifyChatsUpdated()
}
