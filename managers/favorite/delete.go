package favorite

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
)

func (m *FavoriteManager) Delete(ctx context.Context, favoriteID string) error {
	err := m.favoriteClient.Delete(ctx, favoriteID)
	if apiErr, ok := err.(*api.ApiError); ok && apiErr.Code == "not_found" {
		return nil
	}
	return err
}
