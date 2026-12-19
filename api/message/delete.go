package message

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MessageClient) DeleteMessage(ctx context.Context, messageID int, scope string) (*domain.MessageDeletedEvent, error) {
	return api.Send[domain.DeleteMessageRequest, domain.MessageDeletedEvent](
		ctx,
		m.client,
		"POST",
		fmt.Sprintf("/message/%d/delete", messageID),
		&domain.DeleteMessageRequest{Scope: scope},
	)
}

func (m *MessageClient) GetDeletions(ctx context.Context, chatID, afterID, count int) (*domain.MessageDeletions, error) {
	return api.Send[struct{}, domain.MessageDeletions](
		ctx,
		m.client,
		"GET",
		fmt.Sprintf("/chat/%d/deleted?after=%d&count=%d", chatID, afterID, count),
		nil,
	)
}
