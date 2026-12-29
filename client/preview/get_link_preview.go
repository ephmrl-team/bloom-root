package preview

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PreviewClient) GetLinkPreview(chatID int) ([]byte, error) {
	logger.Info("preview", "loading link preview", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("preview", "link preview load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview load failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	c.linkPreviewMu.Lock()
	entry := c.linkPreviews[chatID]
	if entry == nil {
		state := &domain.LinkPreviewState{ChatID: chatID, Status: domain.LinkPreviewStatusIdle}
		c.linkPreviewMu.Unlock()
		stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
		if err != nil {
			logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
			return nil, err
		}
		return stateProto, nil
	}
	state := linkPreviewStateFromEntry(chatID, entry)
	c.linkPreviewMu.Unlock()

	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}
