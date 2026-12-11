package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) UnmuteChat(ctx context.Context, chatID int) (*domain.ChatMuteState, error) {
	return api.Send[struct{}, domain.ChatMuteState](
		ctx,
		c.client,
		"POST",
		fmt.Sprintf("/chat/%d/unmute", chatID),
		nil,
	)
}
