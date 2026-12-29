package chat

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) DeleteDraft(chatID int) ([]byte, error) {
	logger.Info("draft", "deleting draft", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("draft", "draft delete failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft delete failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}
	if err := c.runtime.Database.DeleteDraft(chatID); err != nil {
		logger.Error("draft", "draft delete failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	resultProto, err := protocol.Marshal(&protocol.DeletedDraft{Deleted: true, ChatId: int64(chatID)})
	if err != nil {
		logger.Error("draft", "draft delete marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("draft", "draft deleted", "chat_id", chatID)

	return resultProto, nil
}
