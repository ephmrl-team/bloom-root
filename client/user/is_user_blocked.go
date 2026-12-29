package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) IsUserBlocked(token *core.CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user block state", "user_id", userID)

	if userID == "" {
		logger.Warn("user", "user block state ignored", "reason", "user id is empty")
		return protocol.Marshal(mappers.MapUserBlockStateToProto(&domain.UserBlockState{UserID: userID}))
	}

	if err := c.syncRemoteBlockedUsers(token.Context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}
	c.runtime.Chat.NotifyChatsUpdatedLocal()

	blocked, err := c.runtime.Database.IsUserBlocked(userID)
	if err != nil {
		logger.Error("user", "user block state load failed", "user_id", userID, "error", err)
		return nil, err
	}

	stateProto, err := protocol.Marshal(mappers.MapUserBlockStateToProto(&domain.UserBlockState{UserID: userID, IsBlocked: blocked}))
	if err != nil {
		logger.Error("user", "user block state marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user block state loaded", "user_id", userID, "is_blocked", blocked)

	return stateProto, nil
}
