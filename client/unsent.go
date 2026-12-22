package client

import (
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

type unsentResendFailure struct {
	ID     int64  `json:"id"`
	ChatID int    `json:"chat_id"`
	Error  string `json:"error"`
}

type unsentResendResult struct {
	Sent   []domain.DecryptedMessageWithReply `json:"sent"`
	Failed []unsentResendFailure              `json:"failed"`
}

func (c *BloomClient) GetUnsentMessages(chatID int) ([]byte, error) {
	logger.Info("unsent", "loading unsent messages", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("unsent", "unsent messages load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	messages, err := c.database.GetUnsentMessages(chatID)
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

	messagesJSON, err := json.Marshal(messages)
	if err != nil {
		logger.Error("unsent", "unsent messages marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent messages loaded", "chat_id", chatID, "count", len(messages))

	return messagesJSON, nil
}

func (c *BloomClient) DeleteUnsentMessage(id int64) ([]byte, error) {
	logger.Info("unsent", "deleting unsent message", "id", id)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("unsent", "unsent message delete failed", "id", id, "error", err)
		return nil, err
	}
	if id <= 0 {
		logger.Error("unsent", "unsent message delete failed", "id", id, "reason", "invalid id")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}
	if err := c.database.DeleteUnsentMessage(id); err != nil {
		logger.Error("unsent", "unsent message delete failed", "id", id, "error", err)
		return nil, err
	}

	resultJSON, err := json.Marshal(map[string]any{
		"deleted": true,
		"id":      id,
	})
	if err != nil {
		logger.Error("unsent", "unsent message delete marshal failed", "id", id, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent message deleted", "id", id)

	return resultJSON, nil
}

func (c *BloomClient) ResendUnsentMessage(token *CancelToken, id int64) ([]byte, error) {
	logger.Info("unsent", "resending unsent message", "id", id)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "error", err)
		return nil, err
	}
	if id <= 0 {
		logger.Error("unsent", "unsent message resend failed", "id", id, "reason", "invalid id")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}

	unsent, err := c.database.GetUnsentMessage(id)
	if err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "error", err)
		return nil, err
	}
	if unsent == nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "reason", "not found")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}

	message, err := c.sendMessage(token.context(), unsent.ChatID, unsent.ReplyTo, unsent.Content, unsent.ClientMessageID)
	if err != nil {
		logger.Error("unsent", "unsent message resend failed", "id", id, "chat_id", unsent.ChatID, "error", err)
		return nil, err
	}

	messageJSON, err := json.Marshal(message)
	if err != nil {
		logger.Error("unsent", "unsent message resend marshal failed", "id", id, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent message resent", "id", id, "chat_id", unsent.ChatID, "message_id", message.ID)

	return messageJSON, nil
}

func (c *BloomClient) ResendUnsentMessages(token *CancelToken, chatID int) ([]byte, error) {
	logger.Info("unsent", "resending unsent messages", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("unsent", "unsent messages resend failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	messages, err := c.database.GetUnsentMessages(chatID)
	if err != nil {
		logger.Error("unsent", "unsent messages resend failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	result := unsentResendResult{
		Sent:   []domain.DecryptedMessageWithReply{},
		Failed: []unsentResendFailure{},
	}

	for i := range messages {
		unsent := &messages[i]
		message, sendErr := c.sendMessage(token.context(), unsent.ChatID, unsent.ReplyTo, unsent.Content, unsent.ClientMessageID)
		if sendErr != nil {
			logger.Warn("unsent", "unsent message resend failed", "id", unsent.ID, "chat_id", unsent.ChatID, "error", sendErr)
			result.Failed = append(result.Failed, unsentResendFailure{
				ID:     unsent.ID,
				ChatID: unsent.ChatID,
				Error:  sendErr.Error(),
			})
			continue
		}
		result.Sent = append(result.Sent, *message)
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("unsent", "unsent messages resend marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent messages resend completed", "chat_id", chatID, "sent", len(result.Sent), "failed", len(result.Failed))

	return resultJSON, nil
}
