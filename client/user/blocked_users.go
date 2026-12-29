package user

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *UserClient) BlockedUserSet() map[string]struct{} {
	userIDs, err := c.runtime.Database.GetBlockedUsers()
	if err != nil {
		logger.Warn("user", "blocked users load failed", "error", err)
		return nil
	}

	set := make(map[string]struct{}, len(userIDs))
	for _, userID := range userIDs {
		set[userID] = struct{}{}
	}

	return set
}

func (c *UserClient) ApplyUserBlockState(user *domain.User) {
	if user == nil {
		return
	}

	set := c.BlockedUserSet()
	_, user.IsBlocked = set[user.ID]
}

func (c *UserClient) applyUsersBlockState(users []domain.User) {
	set := c.BlockedUserSet()
	for i := range users {
		_, users[i].IsBlocked = set[users[i].ID]
	}
}

func (c *UserClient) syncRemoteBlockedUsers(ctx context.Context) error {
	users, err := c.runtime.UserManager.GetBlocked(ctx)
	if err != nil {
		return err
	}

	userIDs := make([]string, 0, len(users))
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	return c.runtime.Database.SyncBlockedUsers(userIDs)
}

func (c *UserClient) RefreshBlockedUsers() {
	c.blockedSyncMu.Lock()
	if c.blockedSyncRunning {
		c.blockedSyncPending = true
		c.blockedSyncMu.Unlock()
		return
	}
	c.blockedSyncRunning = true
	c.blockedSyncMu.Unlock()

	go func() {
		defer func() {
			c.blockedSyncMu.Lock()
			c.blockedSyncRunning = false
			c.blockedSyncPending = false
			c.blockedSyncMu.Unlock()
		}()
		defer c.runtime.Recover("blocked-users-sync")

		for {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := c.syncRemoteBlockedUsers(ctx)
			cancel()
			if err != nil {
				logger.Warn("user", "blocked users sync failed", "error", err)
			}

			c.runtime.Chat.NotifyChatsUpdatedLocal()

			c.blockedSyncMu.Lock()
			if !c.blockedSyncPending {
				c.blockedSyncMu.Unlock()
				return
			}
			c.blockedSyncPending = false
			c.blockedSyncMu.Unlock()
		}
	}()
}
