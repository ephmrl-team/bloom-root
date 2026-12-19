package message

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MessageManager) DeleteMessage(ctx context.Context, messageID int, scope string) (*domain.MessageDeletedEvent, error) {
	return m.messageClient.DeleteMessage(ctx, messageID, scope)
}

func (m *MessageManager) GetDeletions(ctx context.Context, chatID, afterID, count int) (*domain.MessageDeletions, error) {
	return m.messageClient.GetDeletions(ctx, chatID, afterID, count)
}
