package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatManager) DeleteChat(ctx context.Context, chatID int, scope string) (*domain.ChatDeletedEvent, error) {
	return c.chatClient.DeleteChat(ctx, chatID, scope)
}
