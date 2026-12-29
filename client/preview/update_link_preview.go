package preview

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PreviewClient) UpdateLinkPreview(chatID int, url string) ([]byte, error) {
	logger.Info("preview", "updating link preview", "chat_id", chatID, "url_length", len(url))

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("preview", "link preview update failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview update failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	state := c.updateLinkPreview(chatID, url)
	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}
