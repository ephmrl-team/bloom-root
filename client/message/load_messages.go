package message

import (
	"context"
	"fmt"
	"sort"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *MessageClient) loadMessagesFromStorage(chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	messagesFromStorage, err := c.runtime.Database.GetMessages(chatID, beforeID, 20)
	if err != nil {
		logger.Error("message", "messages storage load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	logger.Success("message", "messages loaded from storage", "chat_id", chatID, "before_id", beforeID, "count", len(messagesFromStorage))

	c.runtime.Media.StoreMediaKeysFromMessages(messagesFromStorage)

	return mappers.MapDomainMessagesToDecrypted(messagesFromStorage), nil
}

func (c *MessageClient) getChatMessageContext(ctx context.Context, chatID int) (*domain.ChatWithKeys, *identity.User, *identity.User, error) {
	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		return nil, nil, nil, err
	}

	chat, err := c.runtime.Chat.GetChatContext(ctx, chatID, creds.UserID)
	if err != nil {
		return nil, nil, nil, err
	}
	if chat == nil {
		return nil, nil, nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := c.runtime.Chat.GetChatRecipient(&domain.Chat{
		RawChat: chat.RawChat,
	}, creds.UserID)
	if err != nil {
		return nil, nil, nil, err
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: failed to build recipient identity: %w", domain.ErrInvalidUserIdentity, err)
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		return nil, nil, nil, err
	}

	return chat, userIdentity, recipientIdentity, nil
}

func (c *MessageClient) getChatMessages(ctx context.Context, chatID, messageID int, direction messageManager.Direction) ([]domain.Message, error) {
	chat, userIdentity, recipientIdentity, err := c.getChatMessageContext(ctx, chatID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	messages, err := c.runtime.MessageManager.GetMessages(
		ctx,
		chatID,
		messageID,
		direction,
		chat.ChatKey,
		chat.SyncKey,
		userIdentity,
		recipientIdentity,
	)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	sort.SliceStable(messages, func(i, j int) bool {
		return messages[i].ID < messages[j].ID
	})

	logger.Success("message", "messages loaded", "chat_id", chatID, "message_id", messageID, "count", len(messages))

	return messages, nil
}

func (c *MessageClient) getChatMessagesBefore(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	return c.getChatMessages(ctx, chatID, beforeID, messageManager.DirectionBefore)
}

func (c *MessageClient) getChatMessagesAfter(ctx context.Context, chatID, afterID int) ([]domain.Message, error) {
	return c.getChatMessages(ctx, chatID, afterID, messageManager.DirectionAfter)
}

func (c *MessageClient) loadMessagesFromServer(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	messages, err := c.getChatMessagesBefore(ctx, chatID, beforeID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	if len(messages) == 0 {
		logger.Info("message", "no messages found", "chat_id", chatID, "before_id", beforeID)
		return messages, nil
	}

	if err := c.runtime.Database.SaveMessages(messages); err != nil {
		logger.Error("message", "messages save failed", "chat_id", chatID, "count", len(messages), "error", err)
		return nil, err
	}

	oldestContiguousID, err := c.runtime.Database.GetChatOldestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "oldest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	newestContiguousID, err := c.runtime.Database.GetChatNewestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "newest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	oldestMessageID := messages[0].ID
	newestMessageID := messages[len(messages)-1].ID

	if oldestContiguousID == 0 || newestContiguousID == 0 {
		oldestContiguousID = oldestMessageID
		newestContiguousID = newestMessageID
	} else {
		if oldestMessageID < oldestContiguousID &&
			(beforeID == oldestContiguousID || newestMessageID >= oldestContiguousID) {
			oldestContiguousID = oldestMessageID
		}

		if oldestMessageID <= newestContiguousID && newestMessageID > newestContiguousID {
			newestContiguousID = newestMessageID
		}
	}

	if err := c.runtime.Database.SetChatOldestContiguousID(chatID, oldestContiguousID); err != nil {
		logger.Error("message", "oldest message state save failed", "chat_id", chatID, "message_id", oldestContiguousID, "error", err)
		return nil, err
	}
	if err := c.runtime.Database.SetChatNewestContiguousID(chatID, newestContiguousID); err != nil {
		logger.Error("message", "newest message state save failed", "chat_id", chatID, "message_id", newestContiguousID, "error", err)
		return nil, err
	}

	logger.Success("message", "messages loaded from server", "chat_id", chatID, "before_id", beforeID, "count", len(messages))

	return messages, nil
}

func (c *MessageClient) fillMessagesGap(ctx context.Context, chatID, afterID, stopBeforeID int) bool {
	if afterID <= 0 || stopBeforeID <= 0 || afterID >= stopBeforeID {
		return false
	}

	cursor := afterID

	for cursor < stopBeforeID {
		page, err := c.getChatMessagesAfter(ctx, chatID, cursor)
		if err != nil || len(page) == 0 {
			logger.Warn("message", "message gap fill stopped", "chat_id", chatID, "after_id", cursor, "stop_before_id", stopBeforeID, "error", err)
			return false
		}

		if err := c.runtime.Database.SaveMessages(page); err != nil {
			logger.Warn("message", "message gap save failed", "chat_id", chatID, "count", len(page), "error", err)
			return false
		}

		cursor = page[len(page)-1].ID

		if err := c.runtime.Database.SetChatNewestContiguousID(chatID, cursor); err != nil {
			logger.Warn("message", "message gap state save failed", "chat_id", chatID, "message_id", cursor, "error", err)
			return false
		}
	}

	logger.Success("message", "message gap filled", "chat_id", chatID, "after_id", afterID, "stop_before_id", stopBeforeID)

	return true
}

func (c *MessageClient) loadInitialMessages(ctx context.Context, chatID int) ([]domain.Message, error) {
	messages, err := c.getChatMessagesAfter(ctx, chatID, 0)
	if err != nil {
		logger.Warn("message", "initial messages load failed, using local cache", "chat_id", chatID, "error", err)
		return c.runtime.Database.GetMessages(chatID, 0, 20)
	}

	if len(messages) == 0 {
		logger.Info("message", "no initial messages found", "chat_id", chatID)
		return messages, nil
	}

	if err := c.runtime.Database.SaveMessages(messages); err != nil {
		logger.Error("message", "initial messages save failed", "chat_id", chatID, "count", len(messages), "error", err)
		return nil, err
	}

	oldestContiguousID, err := c.runtime.Database.GetChatOldestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "oldest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	newestContiguousID, err := c.runtime.Database.GetChatNewestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "newest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	oldestMessageID := messages[0].ID
	newestMessageID := messages[len(messages)-1].ID

	switch {
	case oldestContiguousID == 0 || newestContiguousID == 0:
		oldestContiguousID = oldestMessageID
		newestContiguousID = newestMessageID
	case oldestMessageID <= newestContiguousID && newestMessageID >= oldestContiguousID:
		if oldestMessageID < oldestContiguousID {
			oldestContiguousID = oldestMessageID
		}
		if newestMessageID > newestContiguousID {
			newestContiguousID = newestMessageID
		}
	case oldestMessageID > newestContiguousID:
		gapFilled := c.fillMessagesGap(ctx, chatID, newestContiguousID, oldestMessageID)

		newestContiguousID, err = c.runtime.Database.GetChatNewestContiguousID(chatID)
		if err != nil {
			logger.Error("message", "newest message state load failed", "chat_id", chatID, "error", err)
			return nil, err
		}

		if gapFilled && newestMessageID > newestContiguousID {
			newestContiguousID = newestMessageID
		}
	}

	if err := c.runtime.Database.SetChatOldestContiguousID(chatID, oldestContiguousID); err != nil {
		logger.Error("message", "oldest message state save failed", "chat_id", chatID, "message_id", oldestContiguousID, "error", err)
		return nil, err
	}
	if err := c.runtime.Database.SetChatNewestContiguousID(chatID, newestContiguousID); err != nil {
		logger.Error("message", "newest message state save failed", "chat_id", chatID, "message_id", newestContiguousID, "error", err)
		return nil, err
	}

	logger.Success("message", "initial messages loaded", "chat_id", chatID, "count", len(messages))

	return messages, nil
}

func (c *MessageClient) loadMessagesAuto(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	localMessages, err := c.runtime.Database.GetMessages(chatID, beforeID, 20)
	if err != nil {
		return nil, err
	}

	logger.Info("message", "auto messages load", "chat_id", chatID, "before_id", beforeID, "local_count", len(localMessages))

	if len(localMessages) == 20 {
		logger.Success("message", "messages loaded from cache", "chat_id", chatID, "before_id", beforeID, "count", len(localMessages))
		return localMessages, nil
	}

	messages, err := c.loadMessagesFromServer(ctx, chatID, beforeID)
	if err != nil {
		if len(localMessages) > 0 {
			logger.Warn("message", "server messages load failed, using local cache", "chat_id", chatID, "before_id", beforeID, "count", len(localMessages), "error", err)
			return localMessages, nil
		}
		return nil, err
	}

	if len(messages) == 0 {
		logger.Info("message", "no server messages, using local cache", "chat_id", chatID, "before_id", beforeID, "count", len(localMessages))
		return localMessages, nil
	}

	logger.Success("message", "messages loaded from server", "chat_id", chatID, "before_id", beforeID, "count", len(messages))

	return messages, nil
}

func (c *MessageClient) LoadMessages(token *core.CancelToken, sourceType string, chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	messages, err := c.loadMessages(token, sourceType, chatID, beforeID)
	if err != nil {
		return nil, err
	}

	c.applyPeerSeen(chatID, messages)

	return messages, nil
}

func (c *MessageClient) loadMessages(token *core.CancelToken, sourceType string, chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
		return nil, err
	}

	logger.Info("message", "loading messages", "chat_id", chatID, "source", sourceType, "before_id", beforeID)

	if sourceType == "storage" {
		messages, err := c.loadMessagesFromStorage(chatID, beforeID)
		if err != nil {
			logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
			return nil, err
		}
		logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(messages))
		return messages, nil
	}

	if beforeID <= 0 {
		messages, err := c.loadInitialMessages(token.Context(), chatID)
		if err != nil {
			logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
			return nil, err
		}

		decrypted := mappers.MapDomainMessagesToDecrypted(messages)
		logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))
		return decrypted, nil
	}

	if sourceType == "server" {
		messages, err := c.loadMessagesFromServer(token.Context(), chatID, beforeID)
		if err != nil {
			logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
			return nil, err
		}

		decrypted := mappers.MapDomainMessagesToDecrypted(messages)
		logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))
		return decrypted, nil
	}

	messages, err := c.loadMessagesAuto(token.Context(), chatID, beforeID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
		return nil, err
	}

	decrypted := mappers.MapDomainMessagesToDecrypted(messages)
	logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))

	return decrypted, nil
}

func (c *MessageClient) LoadMessagesProto(token *core.CancelToken, sourceType string, chatID, beforeID int) ([]byte, error) {
	messages, err := c.LoadMessages(token, sourceType, chatID, beforeID)
	if err != nil {
		return nil, err
	}
	return protocol.Marshal(mappers.MapDecryptedMessagesToProto(messages))
}
