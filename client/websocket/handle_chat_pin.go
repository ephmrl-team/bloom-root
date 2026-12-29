package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleChatPinEvent(chatPinEvent *ChatPinEvent) {
	if chatPinEvent == nil || chatPinEvent.ChatID == 0 {
		logger.Warn("websocket", "chat.pin ignored", "reason", "invalid event")
		return
	}

	c.runtime.Chat.ApplyChatPinState(&domain.ChatPinState{
		ChatID:   chatPinEvent.ChatID,
		IsPinned: chatPinEvent.IsPinned,
	})

	logger.Success("websocket", "chat.pin applied", "chat_id", chatPinEvent.ChatID, "is_pinned", chatPinEvent.IsPinned)
}
