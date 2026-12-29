package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleChatMuteEvent(chatMuteEvent *ChatMuteEvent) {
	if chatMuteEvent == nil || chatMuteEvent.ChatID == 0 {
		logger.Warn("websocket", "chat.mute ignored", "reason", "invalid event")
		return
	}

	c.runtime.Chat.ApplyChatMuteState(&domain.ChatMuteState{
		ChatID:  chatMuteEvent.ChatID,
		IsMuted: chatMuteEvent.IsMuted,
	})

	logger.Success("websocket", "chat.mute applied", "chat_id", chatMuteEvent.ChatID, "is_muted", chatMuteEvent.IsMuted)
}
