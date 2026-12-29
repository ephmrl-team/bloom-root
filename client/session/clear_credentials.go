package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *SessionClient) ClearCredentials() {
	logger.Info("credentials", "clearing credentials")

	c.runtime.Exchange.CancelExchange()
	c.runtime.WebSocket.StopWebSocket()
	c.runtime.Chat.StopChatsSync()

	c.runtime.Message.ResetThreadReached()
	c.runtime.Chat.ResetChatsCache()

	var clearErrs []error

	c.sessionMu.Lock()
	filePath := filepath.Join(c.runtime.StoragePath, "session.dat")
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		logger.Error("credentials", "session file remove failed", "error", err)
		clearErrs = append(clearErrs, fmt.Errorf("failed to remove session file: %w", err))
	}

	c.credentialsMu.Lock()
	c.credentials = nil
	c.credentialsMu.Unlock()
	c.sessionMu.Unlock()

	c.runtime.APIClient.SetToken("")
	c.runtime.User.UpdateUser(nil)

	if c.runtime.Database != nil {
		if err := c.runtime.Database.ClearAll(); err != nil {
			logger.Error("credentials", "database clear failed", "error", err)
			clearErrs = append(clearErrs, fmt.Errorf("failed to clear database: %w", err))
		}
	}

	if len(clearErrs) > 0 {
		c.runtime.ReportBackgroundError(errors.Join(clearErrs...))
		_ = logger.Clear()
		return
	}

	if err := logger.Clear(); err != nil {
		logger.Error("credentials", "log clear failed", "error", err)
	}
}
