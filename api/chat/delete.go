package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) DeleteChat(ctx context.Context, chatID int, scope string) (*domain.ChatDeletedEvent, error) {
	return api.Send[domain.DeleteChatRequest, domain.ChatDeletedEvent](
		ctx,
		c.client,
		"POST",
		fmt.Sprintf("/chat/%d/delete", chatID),
		&domain.DeleteChatRequest{Scope: scope},
	)
}
