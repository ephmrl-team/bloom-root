package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatManager) MuteChat(ctx context.Context, chatID int) (*domain.ChatMuteState, error) {
	return c.chatClient.MuteChat(ctx, chatID)
}

func (c *ChatManager) UnmuteChat(ctx context.Context, chatID int) (*domain.ChatMuteState, error) {
	return c.chatClient.UnmuteChat(ctx, chatID)
}
