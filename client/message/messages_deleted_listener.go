package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *MessageClient) RegisterMessagesDeletedListener(listener core.MessagesDeletedListener) {
	c.listenerMu.Lock()
	c.messagesDeletedListener = listener
	c.listenerMu.Unlock()

	logger.Info("message", "messages deleted listener registered")
}

func (c *MessageClient) UnregisterMessagesDeletedListener() {
	c.listenerMu.Lock()
	c.messagesDeletedListener = nil
	c.listenerMu.Unlock()

	logger.Info("message", "messages deleted listener unregistered")
}
