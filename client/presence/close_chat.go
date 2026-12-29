package presence

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) CloseChat(chatID int) error {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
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

	if err := c.runtime.WebSocket.SendChatEvent("chat.close", chatID); err != nil {
		logger.Error("presence", "close chat event failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("presence", "chat close requested", "chat_id", chatID)

	return nil
}
