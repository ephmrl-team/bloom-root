package user

import (
	"bytes"
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetOrFetchMe(token *core.CancelToken) ([]byte, error) {
	logger.Info("user", "loading current user from cache")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "current user load failed", "error", err)
		return nil, err
	}

	user, err := c.GetOrFetchUserModel(token.Context(), creds.UserID)
	if err != nil {
		logger.Error("user", "current user load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	userJSON, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	if !bytes.Equal(userJSON, creds.UserJSON) {
		c.runtime.Session.UpdateCredentialsUserJSON(userJSON)
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.UpdateUser(userProto)

	logger.Success("user", "current user loaded", "user_id", user.ID)

	return userProto, nil
}
