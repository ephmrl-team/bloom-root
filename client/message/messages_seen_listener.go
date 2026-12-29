package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *MessageClient) RegisterMessagesSeenListener(listener core.MessagesSeenListener) {
	c.listenerMu.Lock()
	c.messagesSeenListener = listener
	c.listenerMu.Unlock()

	logger.Info("seen", "messages seen listener registered")
}

func (c *MessageClient) UnregisterMessagesSeenListener() {
	c.listenerMu.Lock()
	c.messagesSeenListener = nil
	c.listenerMu.Unlock()

	logger.Info("seen", "messages seen listener unregistered")
}
