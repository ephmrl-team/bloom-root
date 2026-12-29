package websocket

import (
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleUserBlockEvent(event *UserBlockEvent) {
	if event == nil || event.UserID == "" {
		logger.Warn("websocket", "user.block ignored", "reason", "invalid event")
		return
	}

	if event.IsBlocked {
		if err := c.runtime.Database.SetUserBlocked(event.UserID); err != nil {
			logger.Warn("websocket", "blocked user save failed", "user_id", event.UserID, "error", err)
			return
		}
	} else {
		if err := c.runtime.Database.DeleteUserBlocked(event.UserID); err != nil {
			logger.Warn("websocket", "blocked user delete failed", "user_id", event.UserID, "error", err)
			return
		}
	}

	logger.Success("websocket", "user.block applied", "user_id", event.UserID, "is_blocked", event.IsBlocked)

	c.runtime.Chat.NotifyChatsUpdated()
}
