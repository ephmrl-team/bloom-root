package message

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) GetUnsentMessages(chatID int) ([]byte, error) {
	logger.Info("unsent", "loading unsent messages", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("unsent", "unsent messages load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	messages, err := c.runtime.Database.GetUnsentMessages(chatID)
	if err != nil {
		logger.Error("unsent", "unsent messages load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if messages == nil {
		messages = []domain.UnsentMessage{}
	}

	for i := range messages {
		content, attachments, preview := mappers.DecodeMessageContent([]byte(messages[i].Content))
		messages[i].Content = content
		messages[i].Attachments = attachments
		messages[i].Preview = preview
	}

	messagesProto, err := protocol.Marshal(mappers.MapUnsentMessagesToProto(messages))
	if err != nil {
		logger.Error("unsent", "unsent messages marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent messages loaded", "chat_id", chatID, "count", len(messages))

	return messagesProto, nil
}
