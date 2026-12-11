package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) PinChat(ctx context.Context, chatID int) (*domain.ChatPinState, error) {
	return api.Send[struct{}, domain.ChatPinState](
		ctx,
		c.client,
		"POST",
		fmt.Sprintf("/chat/%d/pin", chatID),
		nil,
	)
}
