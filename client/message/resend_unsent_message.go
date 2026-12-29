package message

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) ResendUnsentMessage(token *core.CancelToken, id int64) ([]byte, error) {
	logger.Info("unsent", "resending unsent message", "id", id)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "error", err)
		return nil, err
	}
	if id <= 0 {
		logger.Error("unsent", "unsent message resend failed", "id", id, "reason", "invalid id")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}

	unsent, err := c.runtime.Database.GetUnsentMessage(id)
	if err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "error", err)
		return nil, err
	}
	if unsent == nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "reason", "not found")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}

	message, err := c.sendMessage(token.Context(), unsent.ChatID, unsent.ReplyTo, unsent.Content, unsent.ClientMessageID)
	if err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "chat_id", unsent.ChatID, "error", err)
		return nil, err
	}

	messageProto, err := protocol.Marshal(mappers.MapDecryptedMessageWithReplyToProto(message))
	if err != nil {
		logger.Error("unsent", "unsent message resend marshal failed", "id", id, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent message resent", "id", id, "chat_id", unsent.ChatID, "message_id", message.ID)

	return messageProto, nil
}
