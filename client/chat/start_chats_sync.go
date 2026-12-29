package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) StartChatsSync() {
	c.syncMu.Lock()
	if c.syncCancel != nil {
		c.syncMu.Unlock()
		logger.Warn("chat", "chats sync already running")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.syncCancel = cancel
	c.syncDone = done
	c.syncMu.Unlock()

	logger.Info("chat", "chats sync started")

	go func() {
		defer close(done)
		defer c.runtime.Recover("chats-sync")

		c.syncRemoteChats(ctx)
		c.runtime.FreeMemory()

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.syncRemoteChats(ctx)
			}
		}
	}()
}
