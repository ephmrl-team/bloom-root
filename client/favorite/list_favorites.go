package favorite

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *FavoriteClient) ListFavorites(token *core.CancelToken, beforeCreatedAt *time.Time, beforeID string, limit int) ([]byte, error) {
	logger.Info("favorite", "listing favorites", "limit", limit)

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("favorite", "favorites list failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	c.mu.Lock()
	defer c.mu.Unlock()

	page, err := c.runtime.FavoriteManager.List(token.Context(), beforeCreatedAt, beforeID, limit)
	if err != nil {
		logger.Error("favorite", "favorites list failed", "error", err)
		return nil, err
	}
	if page == nil {
		page = &domain.FavoriteList{Favorites: make([]domain.Favorite, 0)}
	}
	if len(page.Favorites) > 0 {
		if err := c.runtime.Database.SaveFavorites(page.Favorites); err != nil {
			logger.Error("favorite", "favorites save failed", "count", len(page.Favorites), "error", err)
			return nil, err
		}
	}

	snapshots := c.decryptFavorites(creds, page.Favorites)
	data, err := json.Marshal(snapshots)
	if err != nil {
		logger.Error("favorite", "favorites marshal failed", "error", err)
		return nil, err
	}

	logger.Success("favorite", "favorites listed", "count", len(snapshots), "has_more", page.HasMore)

	return data, nil
}
