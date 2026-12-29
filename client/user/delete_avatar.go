package user

import (
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) DeleteAvatar(token *core.CancelToken) ([]byte, error) {
	logger.Info("user", "deleting avatar")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "avatar delete failed", "error", err)
		return nil, err
	}

	user, err := c.runtime.UserManager.DeleteAvatar(token.Context())
	if err != nil {
		logger.Error("user", "avatar delete failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "avatar user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: avatar user ID mismatch", domain.ErrIdentityMismatch)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "avatar user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify avatar user: %w", err)
	}

	err = c.runtime.Database.SaveUser(user)
	if err != nil {
		logger.Error("user", "avatar user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	_ = c.runtime.Session.UpdateCredentialsUserJSON(userBytes)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.UpdateUser(userProto)

	logger.Success("user", "avatar deleted", "user_id", user.ID)

	return userProto, nil
}
