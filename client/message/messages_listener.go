package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *MessageClient) RegisterMessagesListener(listener core.MessagesListener) {
	c.listenerMu.Lock()
	c.messagesListener = listener
	c.listenerMu.Unlock()

	logger.Info("message", "messages listener registered")
}

func (c *MessageClient) UnregisterMessagesListener() {
	c.listenerMu.Lock()
	c.messagesListener = nil
	c.listenerMu.Unlock()

	logger.Info("message", "messages listener unregistered")
}

func (c *MessageClient) NotifyNewMessage(messageProto []byte) {
	c.listenerMu.RLock()
	listener := c.messagesListener
	c.listenerMu.RUnlock()

	if listener != nil {
		listener.OnNewMessage(messageProto)
	}
}

func (c *MessageClient) NotifyMessagesSeen(messagesSeenProto []byte) {
	c.listenerMu.RLock()
	listener := c.messagesSeenListener
	c.listenerMu.RUnlock()

	if listener != nil {
		listener.OnMessagesSeen(messagesSeenProto)
	}
}
