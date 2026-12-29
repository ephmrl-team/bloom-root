package client

import (
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) GetDraft(chatID int) ([]byte, error) {
	logger.Info("draft", "loading draft", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("draft", "draft load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft load failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	draft, err := c.database.GetDraft(chatID)
	if err != nil {
		logger.Error("draft", "draft load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if draft == nil {
		draft = &domain.Draft{ChatID: chatID}
	}

	draftProto, err := protocol.Marshal(mappers.MapDraftToProto(draft))
	if err != nil {
		logger.Error("draft", "draft marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("draft", "draft loaded", "chat_id", chatID, "content_length", len(draft.Content))

	return draftProto, nil
}

func (c *BloomClient) SaveDraft(chatID int, content string) ([]byte, error) {
	logger.Info("draft", "saving draft", "chat_id", chatID, "content_length", len(content))

	if _, err := c.getCredentials(); err != nil {
		logger.Error("draft", "draft save failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft save failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}
	if content == "" {
		if err := c.database.DeleteDraft(chatID); err != nil {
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
	if err := c.database.SaveDraft(draft); err != nil {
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

func (c *BloomClient) DeleteDraft(chatID int) ([]byte, error) {
	logger.Info("draft", "deleting draft", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("draft", "draft delete failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft delete failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}
	if err := c.database.DeleteDraft(chatID); err != nil {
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
