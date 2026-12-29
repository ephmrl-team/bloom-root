package user

import (
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *UserClient) UpdateUser(userProto []byte) {
	c.listenerMu.RLock()
	userListener := c.userListener
	c.listenerMu.RUnlock()

	if userListener != nil {
		logger.Info("user", "user listener notified")
		userListener.OnUserUpdated(userProto)
	}
}
