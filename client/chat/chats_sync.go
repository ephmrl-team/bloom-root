package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) syncRemoteChats(ctx context.Context) {
	c.runtime.User.RefreshBlockedUsers()

	_, err := c.getChatsContext(ctx)
	if err != nil {
		logger.Error("chat", "chats sync failed", "error", err)
		return
	}

	c.NotifyChatsUpdated()
}

func (c *ChatClient) ResetChatsCache() {
	c.listenerMu.Lock()
	c.hasLastChatsHash = false
	c.listenerMu.Unlock()
}
