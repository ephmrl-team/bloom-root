package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) GetWallpaper(ctx context.Context) (*domain.ChatWallpaperEvent, error) {
	return api.Send[struct{}, domain.ChatWallpaperEvent](
		ctx,
		u.client,
		"GET",
		"/user/wallpaper",
		nil,
	)
}
