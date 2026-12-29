package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) ApplyChatPinState(state *domain.ChatPinState) {
	if state == nil || state.ChatID == 0 {
		return
	}

	var pinnedAt *time.Time
	if state.IsPinned {
		at := time.Now().UTC()
		pinnedAt = &at
	}

	if err := c.runtime.Database.SetChatPinned(state.ChatID, state.IsPinned, pinnedAt); err != nil {
		logger.Warn("chat", "chat pin state save failed", "chat_id", state.ChatID, "is_pinned", state.IsPinned, "error", err)
		return
	}

	c.NotifyChatsUpdated()
}
