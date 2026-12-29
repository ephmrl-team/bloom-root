package presence

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) RegisterTypingListener(listener core.TypingListener) {
	c.listenerMu.Lock()
	c.typingListener = listener
	c.listenerMu.Unlock()

	logger.Info("typing", "typing listener registered")
}

func (c *PresenceClient) UnregisterTypingListener() {
	c.listenerMu.Lock()
	c.typingListener = nil
	c.listenerMu.Unlock()

	logger.Info("typing", "typing listener unregistered")
}
