package chat

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) DeleteWallpaper(ctx context.Context, chatID int, scope string) (*domain.ChatWallpaperEvent, error) {
	return api.Send[struct{}, domain.ChatWallpaperEvent](
		ctx,
		c.client,
		"DELETE",
		fmt.Sprintf("/chat/%d/wallpaper?scope=%s", chatID, url.QueryEscape(scope)),
		nil,
	)
}
