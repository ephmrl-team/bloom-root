package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) GetWallpaper(ctx context.Context) (*domain.ChatWallpaperEvent, error) {
	return u.userClient.GetWallpaper(ctx)
}
