package user

import (
	"fmt"
	"strings"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetUserByUsername(token *core.CancelToken, username string) ([]byte, error) {
	logger.Info("user", "loading user by username", "username_length", len(username))

	username = strings.TrimSpace(username)
	if username == "" {
		logger.Error("user", "user load failed", "reason", "username is empty")
		return nil, fmt.Errorf("%w: username is empty", domain.ErrNilUser)
	}

	if err := c.syncRemoteBlockedUsers(token.Context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "username", username, "error", err)
	}

	user, err := c.runtime.UserManager.GetByUsername(token.Context(), username)
	if err != nil {
		logger.Error("user", "user load failed", "username", username, "error", err)
		return nil, err
	}
	if user == nil {
		logger.Warn("user", "user not found", "username", username)
		return nil, fmt.Errorf("%w: user %s not found", domain.ErrNilUser, username)
	}

	verified, err := verifyUser(user, user.ID)
	if err != nil {
		logger.Error("user", "user verification failed", "username", username, "error", err)
		return nil, err
	}

	if err := c.runtime.Database.SaveUser(verified); err != nil {
		logger.Error("user", "user save failed", "user_id", verified.ID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(verified)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(verified))
	if err != nil {
		logger.Error("user", "user marshal failed", "user_id", verified.ID, "error", err)
		return nil, err
	}

	logger.Success("user", "user loaded", "user_id", verified.ID, "username", verified.Username)

	return userProto, nil
}
