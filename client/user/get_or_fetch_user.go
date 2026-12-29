package user

import (
	"context"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetOrFetchUserModel(ctx context.Context, userID string) (*domain.User, error) {
	user, err := c.runtime.Database.GetUser(userID)
	if err != nil {
		logger.Error("user", "local user load failed", "user_id", userID, "error", err)
		return nil, err
	}

	if user != nil && !user.CachedAt.IsZero() {
		age := time.Since(user.CachedAt)
		if age >= 0 && age < userCacheTTL {
			logger.Info("user", "user cache hit", "user_id", userID)
			verified, err := verifyUser(user, userID)
			if err != nil {
				return nil, err
			}
			c.ApplyUserBlockState(verified)
			return verified, nil
		}
	}

	logger.Info("user", "fetching user", "user_id", userID)

	user, err = c.runtime.UserManager.Get(ctx, userID)
	if err != nil {
		logger.Error("user", "user fetch failed", "user_id", userID, "error", err)
		return nil, err
	}
	if user == nil {
		logger.Warn("user", "user not found", "user_id", userID)
		return nil, fmt.Errorf("%w: user %s not found", domain.ErrNilUser, userID)
	}

	if err := c.runtime.Database.SaveUser(user); err != nil {
		logger.Error("user", "fetched user save failed", "user_id", userID, "error", err)
		return nil, err
	}

	verified, err := verifyUser(user, userID)
	if err != nil {
		return nil, err
	}
	c.ApplyUserBlockState(verified)
	return verified, nil
}

func verifyUser(user *domain.User, userID string) (*domain.User, error) {
	if user.ID != userID {
		logger.Error("user", "user mismatch", "user_id", userID, "actual_user_id", user.ID)
		return nil, fmt.Errorf("%w: requested %s, got %s", domain.ErrIdentityMismatch, userID, user.ID)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "user verification failed", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to verify user %s: %w", userID, err)
	}

	return user, nil
}

func (c *UserClient) GetOrFetchUser(token *core.CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user from cache", "user_id", userID)

	if err := c.syncRemoteBlockedUsers(token.Context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}

	user, err := c.GetOrFetchUserModel(token.Context(), userID)
	if err != nil {
		logger.Error("user", "user load failed", "user_id", userID, "error", err)
		return nil, err
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user loaded", "user_id", userID)

	return userProto, nil
}
