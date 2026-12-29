package user

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetMe(token *core.CancelToken) ([]byte, error) {
	logger.Info("user", "loading current user")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "current user load failed", "error", err)
		return nil, err
	}

	user, err := c.runtime.UserManager.GetMe(token.Context())
	if err != nil {
		logger.Error("user", "current user load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "current user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: current user ID mismatch", domain.ErrIdentityMismatch)
	}

	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "current user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify current user: %w", err)
	}

	err = c.runtime.Database.SaveUser(user)
	if err != nil {
		logger.Error("user", "current user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	if !bytes.Equal(userBytes, creds.UserJSON) {
		c.runtime.Session.UpdateCredentialsUserJSON(userBytes)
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
