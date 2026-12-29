package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleMessageDeletedEvent(event *domain.MessageDeletedEvent) {
	if event == nil || event.ChatID == 0 || len(event.MessageIDs) == 0 {
		logger.Warn("websocket", "message.deleted ignored", "reason", "invalid event")
		return
	}

	c.runtime.Message.ApplyMessageDeletedEvent(event)
}
