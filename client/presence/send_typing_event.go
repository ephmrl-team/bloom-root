package presence

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) sendTypingEvent(chatID int, isTyping bool) error {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("typing", "typing event failed", "chat_id", chatID, "is_typing", isTyping, "error", err)
		return err
	}

	if chatID <= 0 {
		logger.Warn("typing", "typing event failed", "reason", "invalid chat id", "chat_id", chatID)
		return fmt.Errorf("%w: chat id must be positive", domain.ErrInvalidChat)
	}

	eventType := "typing.stop"
	if isTyping {
		eventType = "typing.start"
	}

	if err := c.runtime.WebSocket.SendChatEvent(eventType, chatID); err != nil {
		logger.Error("typing", "typing event failed", "chat_id", chatID, "is_typing", isTyping, "error", err)
		return err
	}

	logger.Info("typing", "typing event requested", "chat_id", chatID, "is_typing", isTyping)

	return nil
}
