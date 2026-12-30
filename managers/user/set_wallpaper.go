package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) SetWallpaper(ctx context.Context, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error) {
	return u.userClient.SetWallpaper(ctx, payload, uploadID)
}
