package chat

import (
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) StopChatsSync() {
	c.syncMu.Lock()
	cancel := c.syncCancel
	done := c.syncDone
	c.syncCancel = nil
	c.syncDone = nil
	if cancel != nil {
		cancel()
	}
	c.syncMu.Unlock()

	if done != nil {
		logger.Info("chat", "chats sync stopping")
		<-done
		logger.Info("chat", "chats sync stopped")
		c.runtime.FreeMemory()
	}
}
