package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) UnblockUser(token *core.CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "unblocking user", "user_id", userID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "unblock user failed", "user_id", userID, "error", err)
		return nil, err
	}

	state, err := c.runtime.UserManager.Unblock(token.Context(), userID)
	if err != nil {
		logger.Error("user", "unblock user failed", "user_id", userID, "error", err)
		return nil, err
	}

	if err := c.runtime.Database.DeleteUserBlocked(state.UserID); err != nil {
		logger.Warn("user", "blocked user delete failed", "user_id", state.UserID, "error", err)
	}
	c.RefreshBlockedUsers()

	stateProto, err := protocol.Marshal(mappers.MapUserBlockStateToProto(state))
	if err != nil {
		logger.Error("user", "unblock user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user unblocked", "user_id", state.UserID, "blocker_id", creds.UserID)

	return stateProto, nil
}
