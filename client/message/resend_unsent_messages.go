package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) ResendUnsentMessages(token *core.CancelToken, chatID int) ([]byte, error) {
	logger.Info("unsent", "resending unsent messages", "chat_id", chatID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("unsent", "unsent messages resend failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	messages, err := c.runtime.Database.GetUnsentMessages(chatID)
	if err != nil {
		logger.Error("unsent", "unsent messages resend failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	result := &protocol.UnsentResendResult{
		Sent:   []*protocol.DecryptedMessageWithReply{},
		Failed: []*protocol.UnsentResendFailure{},
	}

	for i := range messages {
		unsent := &messages[i]
		message, sendErr := c.sendMessage(token.Context(), unsent.ChatID, unsent.ReplyTo, unsent.Content, unsent.ClientMessageID)
		if sendErr != nil {
			logger.Warn("unsent", "unsent message resend failed", "id", unsent.ID, "chat_id", unsent.ChatID, "error", sendErr)
			result.Failed = append(result.Failed, &protocol.UnsentResendFailure{
				Id:     unsent.ID,
				ChatId: int64(unsent.ChatID),
				Error:  sendErr.Error(),
			})
			continue
		}
		result.Sent = append(result.Sent, mappers.MapDecryptedMessageWithReplyToProto(message))
	}

	resultProto, err := protocol.Marshal(result)
	if err != nil {
		logger.Error("unsent", "unsent messages resend marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent messages resend completed", "chat_id", chatID, "sent", len(result.Sent), "failed", len(result.Failed))

	return resultProto, nil
}
