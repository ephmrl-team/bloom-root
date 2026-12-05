package message

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MessageClient) GetThreadMessages(ctx context.Context, chatID, messageID, beforeID, afterID, count int) (*domain.RawThreadMessages, error) {
	path := fmt.Sprintf("/chat/%d/messages/%d/thread/after/%d?count=%d", chatID, messageID, afterID, count)
	if beforeID > 0 {
		path = fmt.Sprintf("/chat/%d/messages/%d/thread/before/%d?count=%d", chatID, messageID, beforeID, count)
	}

	return api.Send[struct{}, domain.RawThreadMessages](ctx, m.client, "GET", path, nil)
}
