package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatManager) SetWallpaper(ctx context.Context, chatID int, scope, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error) {
	return c.chatClient.SetWallpaper(ctx, chatID, scope, payload, uploadID)
}
