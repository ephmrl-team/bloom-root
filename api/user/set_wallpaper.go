package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) SetWallpaper(ctx context.Context, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error) {
	return api.Send[domain.SetChatWallpaperRequest, domain.ChatWallpaperEvent](
		ctx,
		u.client,
		"PUT",
		"/user/wallpaper",
		&domain.SetChatWallpaperRequest{Payload: payload, UploadID: uploadID},
	)
}
