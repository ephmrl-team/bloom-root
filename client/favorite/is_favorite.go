package favorite

import "github.com/ephmrl-team/bloom-root/logger"

func (c *FavoriteClient) IsFavorite(messageID int) (bool, error) {
	if messageID <= 0 {
		return false, nil
	}
	isFavorite, err := c.runtime.Database.IsFavorite(messageID)
	if err != nil {
		logger.Error("favorite", "favorite check failed", "source_message_id", messageID, "error", err)
		return false, err
	}
	return isFavorite, nil
}
