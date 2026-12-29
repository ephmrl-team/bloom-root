package preview

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PreviewClient) CancelLinkPreview(chatID int) ([]byte, error) {
	logger.Info("preview", "canceling link preview", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("preview", "link preview cancel failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview cancel failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	state := c.CancelLinkPreviewState(chatID)
	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}
