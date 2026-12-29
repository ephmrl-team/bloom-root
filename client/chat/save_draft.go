package chat

import (
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) SaveDraft(chatID int, content string) ([]byte, error) {
	logger.Info("draft", "saving draft", "chat_id", chatID, "content_length", len(content))

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("draft", "draft save failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft save failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}
	if content == "" {
		if err := c.runtime.Database.DeleteDraft(chatID); err != nil {
			logger.Error("draft", "draft save failed", "chat_id", chatID, "error", err)
			return nil, err
		}
		draftProto, err := protocol.Marshal(mappers.MapDraftToProto(&domain.Draft{ChatID: chatID}))
		if err != nil {
			logger.Error("draft", "draft marshal failed", "chat_id", chatID, "error", err)
			return nil, err
		}
		logger.Success("draft", "draft cleared", "chat_id", chatID)
		return draftProto, nil
	}

	draft := &domain.Draft{
		ChatID:    chatID,
		Content:   content,
		UpdatedAt: time.Now().UTC(),
	}
	if err := c.runtime.Database.SaveDraft(draft); err != nil {
		logger.Error("draft", "draft save failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	draftProto, err := protocol.Marshal(mappers.MapDraftToProto(draft))
	if err != nil {
		logger.Error("draft", "draft marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("draft", "draft saved", "chat_id", chatID, "content_length", len(content))

	return draftProto, nil
}
