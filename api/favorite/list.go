package favorite

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *FavoriteClient) List(ctx context.Context, beforeCreatedAt *time.Time, beforeID string, limit int) (*domain.FavoriteList, error) {
	values := url.Values{}
	if beforeCreatedAt != nil && beforeID != "" {
		values.Set("before_created_at", beforeCreatedAt.UTC().Format(time.RFC3339Nano))
		values.Set("before_id", beforeID)
	}
	if limit > 0 {
		values.Set("limit", strconv.Itoa(limit))
	}

	path := "/favorites"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return api.Send[struct{}, domain.FavoriteList](ctx, c.client, "GET", path, nil)
}
