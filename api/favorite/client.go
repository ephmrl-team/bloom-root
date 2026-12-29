package favorite

import "github.com/ephmrl-team/bloom-root/api"

type FavoriteClient struct {
	client *api.Client
}

func NewFavoriteClient(client *api.Client) *FavoriteClient {
	return &FavoriteClient{client: client}
}
