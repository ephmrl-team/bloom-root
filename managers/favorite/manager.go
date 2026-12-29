package favorite

import "github.com/ephmrl-team/bloom-root/api/favorite"

type FavoriteManager struct {
	favoriteClient *favorite.FavoriteClient
}

func NewFavoriteManager(favoriteClient *favorite.FavoriteClient) *FavoriteManager {
	return &FavoriteManager{favoriteClient: favoriteClient}
}
