package user

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) SearchUsers(token *core.CancelToken, query string) ([]byte, error) {
	logger.Info("user", "searching users", "query_length", len(query))

	users, err := c.runtime.UserManager.Search(token.Context(), query)
	if err != nil {
		logger.Error("user", "user search failed", "query_length", len(query), "error", err)
		return nil, err
	}
	if users == nil || len(*users) == 0 {
		logger.Info("user", "users searched", "count", 0)
		return protocol.Marshal(&protocol.UserList{})
	}

	for i := range *users {
		if _, err := mappers.ConvertUserToIdentity(&(*users)[i]); err != nil {
			logger.Error("user", "search result verification failed", "user_id", (*users)[i].ID, "error", err)
			return nil, fmt.Errorf("failed to verify user %s from search results: %w", (*users)[i].ID, err)
		}
	}

	err = c.runtime.Database.SaveUsers(*users)
	if err != nil {
		logger.Warn("user", "search results save failed", "count", len(*users), "error", err)
		return nil, err
	}

	c.applyUsersBlockState(*users)

	usersProto, err := protocol.Marshal(mappers.MapUserListToProto(*users))
	if err != nil {
		logger.Error("user", "search results marshal failed", "count", len(*users), "error", err)
		return nil, err
	}

	logger.Success("user", "users searched", "count", len(*users))

	return usersProto, nil
}
