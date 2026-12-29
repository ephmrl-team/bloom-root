package chat

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) GetDraft(chatID int) ([]byte, error) {
	logger.Info("draft", "loading draft", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("draft", "draft load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("draft", "draft load failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	draft, err := c.runtime.Database.GetDraft(chatID)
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
