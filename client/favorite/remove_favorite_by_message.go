package favorite

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *FavoriteClient) RemoveFavoriteByMessage(token *core.CancelToken, messageID int) ([]byte, error) {
	if messageID <= 0 {
		return nil, domain.ErrInvalidFavorite
	}

	logger.Info("favorite", "removing favorite by source message", "source_message_id", messageID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("favorite", "favorite remove failed", "source_message_id", messageID, "error", err)
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	favorite, err := c.runtime.Database.GetFavoriteBySourceMessage(messageID)
	if err != nil {
		logger.Error("favorite", "favorite load failed", "source_message_id", messageID, "error", err)
		return nil, err
	}
	if favorite != nil {
		if err := c.runtime.FavoriteManager.Delete(token.Context(), favorite.ID); err != nil {
			logger.Error("favorite", "favorite delete failed", "favorite_id", favorite.ID, "error", err)
			return nil, err
		}
		if err := c.runtime.Database.DeleteFavorite(favorite.ID); err != nil {
			logger.Error("favorite", "favorite local delete failed", "favorite_id", favorite.ID, "error", err)
			return nil, err
		}
	}

	data, err := json.Marshal(domain.SuccessResponse{Success: true})
	if err != nil {
		logger.Error("favorite", "favorite remove marshal failed", "source_message_id", messageID, "error", err)
		return nil, err
	}

	logger.Success("favorite", "favorite removed", "source_message_id", messageID)

	return data, nil
}
