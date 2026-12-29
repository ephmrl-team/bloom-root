package favorite

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *FavoriteClient) DeleteFavorite(token *core.CancelToken, favoriteID string) ([]byte, error) {
	if favoriteID == "" {
		return nil, domain.ErrInvalidFavorite
	}

	logger.Info("favorite", "deleting favorite", "favorite_id", favoriteID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("favorite", "favorite delete failed", "favorite_id", favoriteID, "error", err)
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.runtime.FavoriteManager.Delete(token.Context(), favoriteID); err != nil {
		logger.Error("favorite", "favorite delete failed", "favorite_id", favoriteID, "error", err)
		return nil, err
	}
	if err := c.runtime.Database.DeleteFavorite(favoriteID); err != nil {
		logger.Error("favorite", "favorite local delete failed", "favorite_id", favoriteID, "error", err)
		return nil, err
	}

	data, err := json.Marshal(domain.SuccessResponse{Success: true})
	if err != nil {
		logger.Error("favorite", "favorite delete marshal failed", "favorite_id", favoriteID, "error", err)
		return nil, err
	}

	logger.Success("favorite", "favorite deleted", "favorite_id", favoriteID)

	return data, nil
}
