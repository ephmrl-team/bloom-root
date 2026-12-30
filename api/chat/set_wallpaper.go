package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) SetWallpaper(ctx context.Context, chatID int, scope, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error) {
	return api.Send[domain.SetChatWallpaperRequest, domain.ChatWallpaperEvent](
		ctx,
		c.client,
		"PUT",
		fmt.Sprintf("/chat/%d/wallpaper", chatID),
		&domain.SetChatWallpaperRequest{Scope: scope, Payload: payload, UploadID: uploadID},
	)
}
