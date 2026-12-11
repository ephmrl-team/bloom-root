package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatManager) PinChat(ctx context.Context, chatID int) (*domain.ChatPinState, error) {
	return c.chatClient.PinChat(ctx, chatID)
}

func (c *ChatManager) UnpinChat(ctx context.Context, chatID int) (*domain.ChatPinState, error) {
	return c.chatClient.UnpinChat(ctx, chatID)
}
