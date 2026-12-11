package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) UnpinChat(ctx context.Context, chatID int) (*domain.ChatPinState, error) {
	return api.Send[struct{}, domain.ChatPinState](
		ctx,
		c.client,
		"POST",
		fmt.Sprintf("/chat/%d/unpin", chatID),
		nil,
	)
}
