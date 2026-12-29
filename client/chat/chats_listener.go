package chat

import (
	"crypto/sha256"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) RegisterChatsListener(listener core.ChatsListener) {
	c.listenerMu.Lock()
	c.chatsListener = listener
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener registered")

	go func() {
		defer c.runtime.Recover("chats-listener-refresh")

		c.NotifyChatsUpdated()
	}()
}

func (c *ChatClient) UnregisterChatsListener() {
	c.listenerMu.Lock()
	c.chatsListener = nil
	c.hasLastChatsHash = false
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener unregistered")
}

func (c *ChatClient) NotifyChatsUpdated() {
	c.NotifyChatsUpdatedLocal()
}

func (c *ChatClient) NotifyChatsUpdatedLocal() {
	c.listenerMu.RLock()
	listener := c.chatsListener
	c.listenerMu.RUnlock()

	if listener == nil || c.runtime.Database == nil {
		return
	}

	localChatsBytes, err := c.GetLocalChats()
	if err != nil {
		logger.Error("chat", "local chats refresh failed", "error", err)
		return
	}

	hash := sha256.Sum256(localChatsBytes)

	c.listenerMu.Lock()
	listener = c.chatsListener
	if listener == nil || (c.hasLastChatsHash && c.lastChatsHash == hash) {
		c.listenerMu.Unlock()
		return
	}
	c.lastChatsHash = hash
	c.hasLastChatsHash = true
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener notified")

	listener.OnChatsUpdated(localChatsBytes)
}
