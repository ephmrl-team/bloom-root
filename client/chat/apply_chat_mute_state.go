package chat

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) ApplyChatMuteState(state *domain.ChatMuteState) {
	if state == nil || state.ChatID == 0 {
		return
	}

	if err := c.runtime.Database.SetChatMuted(state.ChatID, state.IsMuted); err != nil {
		logger.Warn("chat", "chat mute state save failed", "chat_id", state.ChatID, "is_muted", state.IsMuted, "error", err)
		return
	}

	c.NotifyChatsUpdated()
}
