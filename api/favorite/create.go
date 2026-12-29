package favorite

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *FavoriteClient) Create(ctx context.Context, req *domain.Favorite) (*domain.Favorite, error) {
	return api.Send[domain.Favorite, domain.Favorite](ctx, c.client, "POST", "/favorite/create", req)
}
