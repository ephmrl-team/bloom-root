package client

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

type TypingUpdateEvent struct {
	Type     string `json:"type"`
	ChatID   int    `json:"chat_id"`
	UserID   string `json:"user_id"`
	IsTyping bool   `json:"is_typing"`
}

func (c *BloomClient) StartTyping(chatID int) error {
	return c.sendTypingEvent(chatID, true)
}

func (c *BloomClient) StopTyping(chatID int) error {
	return c.sendTypingEvent(chatID, false)
}

func (c *BloomClient) sendTypingEvent(chatID int, isTyping bool) error {
	if _, err := c.getCredentials(); err != nil {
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

	if err := c.sendChatEvent(eventType, chatID); err != nil {
		logger.Error("typing", "typing event failed", "chat_id", chatID, "is_typing", isTyping, "error", err)
		return err
	}

	logger.Info("typing", "typing event requested", "chat_id", chatID, "is_typing", isTyping)

	return nil
}

func (c *BloomClient) handleTypingUpdateEvent(event *TypingUpdateEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "typing.update ignored", "reason", "invalid event")
		return
	}

	typingProto, err := protocol.Marshal(&protocol.TypingUpdateEvent{
		Type:     event.Type,
		ChatId:   int64(event.ChatID),
		UserId:   event.UserID,
		IsTyping: event.IsTyping,
	})
	if err != nil {
		logger.Error("websocket", "typing.update marshal failed", "chat_id", event.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	typingListener := c.typingListener
	c.listenerMu.RUnlock()

	if typingListener != nil {
		typingListener.OnTypingUpdated(typingProto)
	}

	logger.Success("websocket", "typing.update applied", "chat_id", event.ChatID, "user_id", event.UserID, "is_typing", event.IsTyping)
}

func (c *BloomClient) RegisterTypingListener(listener TypingListener) {
	c.listenerMu.Lock()
	c.typingListener = listener
	c.listenerMu.Unlock()

	logger.Info("typing", "typing listener registered")
}

func (c *BloomClient) UnregisterTypingListener() {
	c.listenerMu.Lock()
	c.typingListener = nil
	c.listenerMu.Unlock()

	logger.Info("typing", "typing listener unregistered")
}
