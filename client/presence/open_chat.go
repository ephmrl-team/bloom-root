package presence

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) OpenChat(chatID int) error {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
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

	if err := c.runtime.WebSocket.SendChatEvent("chat.open", chatID); err != nil {
		logger.Error("presence", "open chat event failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("presence", "chat open requested", "chat_id", chatID)

	return nil
}
