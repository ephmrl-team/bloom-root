package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetBlockedUsers(token *core.CancelToken) ([]byte, error) {
	logger.Info("user", "loading blocked users")

	users, err := c.runtime.UserManager.GetBlocked(token.Context())
	if err != nil {
		logger.Error("user", "blocked users load failed", "error", err)
		return nil, err
	}
	if users == nil {
		users = []domain.User{}
	}

	userIDs := make([]string, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID)
		users[i].IsBlocked = true
	}
	if err := c.runtime.Database.SyncBlockedUsers(userIDs); err != nil {
		logger.Warn("user", "blocked users sync failed", "error", err)
	}
	c.runtime.Chat.NotifyChatsUpdatedLocal()

	usersProto, err := protocol.Marshal(mappers.MapUserListToProto(users))
	if err != nil {
		logger.Error("user", "blocked users marshal failed", "error", err)
		return nil, err
	}

	logger.Success("user", "blocked users loaded", "count", len(users))

	return usersProto, nil
}
