package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatManager) DeleteWallpaper(ctx context.Context, chatID int, scope string) (*domain.ChatWallpaperEvent, error) {
	return c.chatClient.DeleteWallpaper(ctx, chatID, scope)
}
