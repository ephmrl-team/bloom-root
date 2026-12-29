package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *FavoriteManager) List(ctx context.Context, beforeCreatedAt *time.Time, beforeID string, limit int) (*domain.FavoriteList, error) {
	return m.favoriteClient.List(ctx, beforeCreatedAt, beforeID, limit)
}
