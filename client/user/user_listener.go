package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *UserClient) RegisterUserListener(listener core.UserListener) {
	c.listenerMu.Lock()
	c.userListener = listener
	c.listenerMu.Unlock()

	logger.Info("user", "user listener registered")

	go func() {
		defer c.runtime.Recover("user-listener-refresh")

		if _, err := c.GetOrFetchMe(nil); err != nil {
			logger.Warn("user", "current user refresh failed", "error", err)
		}
	}()
}

func (c *UserClient) UnregisterUserListener() {
	c.listenerMu.Lock()
	c.userListener = nil
	c.listenerMu.Unlock()

	logger.Info("user", "user listener unregistered")
}
