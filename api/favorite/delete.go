package favorite

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ephmrl-team/bloom-root/api"
)

func (c *FavoriteClient) Delete(ctx context.Context, favoriteID string) error {
	return api.SendNoContent[struct{}](ctx, c.client, "POST", fmt.Sprintf("/favorite/%s/delete", url.PathEscape(favoriteID)), nil)
}
