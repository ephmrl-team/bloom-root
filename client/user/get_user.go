package user

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetUser(token *core.CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user", "user_id", userID)

	if err := c.syncRemoteBlockedUsers(token.Context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}

	user, err := c.runtime.UserManager.Get(token.Context(), userID)
	if err != nil {
		logger.Error("user", "user load failed", "user_id", userID, "error", err)
		return nil, err
	}
	if user == nil {
		logger.Warn("user", "user not found", "user_id", userID)
		return nil, fmt.Errorf("%w: user %s not found", domain.ErrNilUser, userID)
	}

	if user.ID != userID {
		logger.Error("user", "user mismatch", "user_id", userID, "actual_user_id", user.ID)
		return nil, fmt.Errorf("%w: requested %s, got %s", domain.ErrIdentityMismatch, userID, user.ID)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "user verification failed", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to verify user %s: %w", userID, err)
	}

	err = c.runtime.Database.SaveUser(user)
	if err != nil {
		logger.Error("user", "user save failed", "user_id", userID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(user)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user loaded", "user_id", userID)

	return userProto, nil
}
