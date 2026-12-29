package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) SyncMessages(token *core.CancelToken, chatID, afterID int) ([]domain.DecryptedMessageWithReply, error) {
	messages, err := c.syncMessages(token, chatID, afterID)
	if err != nil {
		return nil, err
	}

	c.applyPeerSeen(chatID, messages)

	return messages, nil
}

func (c *MessageClient) syncMessages(token *core.CancelToken, chatID, afterID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("message", "messages sync failed", "chat_id", chatID, "after_id", afterID, "error", err)
		return nil, err
	}

	logger.Info("message", "syncing messages", "chat_id", chatID, "after_id", afterID)

	if afterID <= 0 {
		messages, err := c.loadInitialMessages(token.Context(), chatID)
		if err != nil {
			logger.Error("message", "messages sync failed", "chat_id", chatID, "after_id", afterID, "error", err)
			return nil, err
		}

		decrypted := mappers.MapDomainMessagesToDecrypted(messages)
		logger.Success("message", "messages synced", "chat_id", chatID, "after_id", afterID, "count", len(decrypted))
		return decrypted, nil
	}

	var result []domain.Message
	cursor := afterID

	for {
		page, err := c.getChatMessagesAfter(token.Context(), chatID, cursor)
		if err != nil {
			logger.Error("message", "messages sync page failed", "chat_id", chatID, "after_id", cursor, "error", err)
			return nil, err
		}
		if len(page) == 0 {
			break
		}

		if err := c.runtime.Database.SaveMessages(page); err != nil {
			logger.Error("message", "messages sync save failed", "chat_id", chatID, "count", len(page), "error", err)
			return nil, err
		}

		result = append(result, page...)
		cursor = page[len(page)-1].ID

		if len(page) < 20 {
			break
		}
	}

	decrypted := mappers.MapDomainMessagesToDecrypted(result)
	logger.Success("message", "messages synced", "chat_id", chatID, "after_id", afterID, "count", len(decrypted))

	return decrypted, nil
}

func (c *MessageClient) SyncMessagesProto(token *core.CancelToken, chatID, afterID int) ([]byte, error) {
	messages, err := c.SyncMessages(token, chatID, afterID)
	if err != nil {
		return nil, err
	}
	return protocol.Marshal(mappers.MapDecryptedMessagesToProto(messages))
}
