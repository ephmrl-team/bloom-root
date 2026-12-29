package session

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *SessionClient) UpdateCredentialsUser(userProto []byte) error {
	var payload protocol.User
	if err := protocol.Unmarshal(userProto, &payload); err != nil {
		logger.Error("credentials", "user proto decode failed", "error", err)
		return err
	}

	userJSON, err := json.Marshal(mappers.MapProtoToUser(&payload))
	if err != nil {
		logger.Error("credentials", "user marshal failed", "error", err)
		return err
	}

	return c.UpdateCredentialsUserJSON(userJSON)
}

func (c *SessionClient) UpdateCredentialsUserJSON(userJSON []byte) error {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	creds, err := c.loadCredentialsLocked()
	if err != nil {
		logger.Error("credentials", "credentials load failed", "error", err)
		return err
	}

	creds.UserJSON = append([]byte(nil), userJSON...)

	if err := c.saveCredentialsLocked(creds); err != nil {
		logger.Error("credentials", "credentials update failed", "user_id", creds.UserID, "error", err)
		return err
	}

	logger.Success("credentials", "credentials updated", "user_id", creds.UserID)

	return nil
}
