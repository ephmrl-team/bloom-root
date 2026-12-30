package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) DeleteWallpaper(ctx context.Context) (*domain.ChatWallpaperEvent, error) {
	return u.userClient.DeleteWallpaper(ctx)
}
