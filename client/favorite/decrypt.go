package favorite

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *FavoriteClient) decryptFavorite(creds *domain.SavedCredentials, favorite *domain.Favorite) (*domain.FavoriteSnapshot, error) {
	snapshot, err := c.runtime.FavoriteManager.Decrypt(creds, favorite)
	if err != nil {
		return nil, err
	}
	snapshot.FavoriteID = favorite.ID
	snapshot.CreatedAt = favorite.CreatedAt
	c.storeFavoriteMediaKeys(snapshot)
	return snapshot, nil
}

func (c *FavoriteClient) decryptFavorites(creds *domain.SavedCredentials, favorites []domain.Favorite) []domain.FavoriteSnapshot {
	snapshots := make([]domain.FavoriteSnapshot, 0, len(favorites))
	for i := range favorites {
		snapshot, err := c.decryptFavorite(creds, &favorites[i])
		if err != nil {
			logger.Warn("favorite", "favorite decrypt failed", "favorite_id", favorites[i].ID, "error", err)
			continue
		}
		snapshots = append(snapshots, *snapshot)
	}
	return snapshots
}

func (c *FavoriteClient) storeFavoriteMediaKeys(snapshot *domain.FavoriteSnapshot) {
	if snapshot == nil {
		return
	}
	c.storeEnvelopeMediaKeys(snapshot.Message.Envelope)
	if snapshot.ReplyTo != nil {
		c.storeEnvelopeMediaKeys(snapshot.ReplyTo.Message.Envelope)
	}
}

func (c *FavoriteClient) storeEnvelopeMediaKeys(envelope *domain.MediaEnvelope) {
	if envelope == nil {
		return
	}
	content, err := json.Marshal(envelope)
	if err != nil {
		logger.Warn("favorite", "favorite media envelope marshal failed", "error", err)
		return
	}
	c.runtime.Media.StoreMediaKeysFromContent(content)
}
