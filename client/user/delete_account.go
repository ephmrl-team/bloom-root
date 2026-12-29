package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *UserClient) DeleteAccount(token *core.CancelToken) error {
	logger.Info("user", "deleting account")

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("user", "delete account failed", "error", err)
		return err
	}

	if err := c.runtime.UserManager.Delete(token.Context()); err != nil {
		logger.Error("user", "delete account failed", "error", err)
		return err
	}

	c.runtime.Session.ClearCredentials()

	logger.Success("user", "account deleted")

	return nil
}
