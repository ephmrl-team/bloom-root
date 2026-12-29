package favorite

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *FavoriteClient) SyncFavorites(token *core.CancelToken) ([]byte, error) {
	logger.Info("favorite", "syncing favorites")

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("favorite", "favorites sync failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	c.mu.Lock()
	defer c.mu.Unlock()

	ctx := token.Context()
	all := make([]domain.Favorite, 0)
	var beforeCreatedAt *time.Time
	beforeID := ""

	for {
		page, err := c.runtime.FavoriteManager.List(ctx, beforeCreatedAt, beforeID, domain.MaxFavoritesPageSize)
		if err != nil {
			logger.Error("favorite", "favorites sync failed", "error", err)
			return nil, err
		}
		if page == nil || len(page.Favorites) == 0 {
			break
		}
		all = append(all, page.Favorites...)
		if !page.HasMore {
			break
		}

		last := page.Favorites[len(page.Favorites)-1]
		createdAt := last.CreatedAt
		beforeCreatedAt = &createdAt
		beforeID = last.ID
	}

	if err := c.runtime.Database.ReplaceFavorites(all); err != nil {
		logger.Error("favorite", "favorites replace failed", "count", len(all), "error", err)
		return nil, err
	}

	snapshots := c.decryptFavorites(creds, all)
	data, err := json.Marshal(snapshots)
	if err != nil {
		logger.Error("favorite", "favorites marshal failed", "error", err)
		return nil, err
	}

	logger.Success("favorite", "favorites synced", "count", len(snapshots))

	return data, nil
}
