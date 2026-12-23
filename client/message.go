package client

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *BloomClient) loadMessagesFromStorage(chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	messagesFromStorage, err := c.database.GetMessages(chatID, beforeID, 20)
	if err != nil {
		logger.Error("message", "messages storage load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	logger.Success("message", "messages loaded from storage", "chat_id", chatID, "before_id", beforeID, "count", len(messagesFromStorage))

	c.storeMediaKeysFromMessages(messagesFromStorage)

	return mappers.MapDomainMessagesToDecrypted(messagesFromStorage), nil
}

func (c *BloomClient) getChatMessageContext(ctx context.Context, chatID int) (*domain.ChatWithKeys, *identity.User, *identity.User, error) {
	creds, err := c.getCredentials()
	if err != nil {
		return nil, nil, nil, err
	}

	chat, err := c.getChatContext(ctx, chatID, creds.UserID)
	if err != nil {
		return nil, nil, nil, err
	}
	if chat == nil {
		return nil, nil, nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := getChatRecipient(&domain.Chat{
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

func (c *BloomClient) getChatMessages(ctx context.Context, chatID, messageID int, direction messageManager.Direction) ([]domain.Message, error) {
	chat, userIdentity, recipientIdentity, err := c.getChatMessageContext(ctx, chatID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	messages, err := c.messageManager.GetMessages(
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

func (c *BloomClient) getChatMessagesBefore(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	return c.getChatMessages(ctx, chatID, beforeID, messageManager.DirectionBefore)
}

func (c *BloomClient) getChatMessagesAfter(ctx context.Context, chatID, afterID int) ([]domain.Message, error) {
	return c.getChatMessages(ctx, chatID, afterID, messageManager.DirectionAfter)
}

func (c *BloomClient) loadMessagesFromServer(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	messages, err := c.getChatMessagesBefore(ctx, chatID, beforeID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "before_id", beforeID, "error", err)
		return nil, err
	}

	if len(messages) == 0 {
		logger.Info("message", "no messages found", "chat_id", chatID, "before_id", beforeID)
		return messages, nil
	}

	if err := c.database.SaveMessages(messages); err != nil {
		logger.Error("message", "messages save failed", "chat_id", chatID, "count", len(messages), "error", err)
		return nil, err
	}

	oldestContiguousID, err := c.database.GetChatOldestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "oldest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	newestContiguousID, err := c.database.GetChatNewestContiguousID(chatID)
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

	if err := c.database.SetChatOldestContiguousID(chatID, oldestContiguousID); err != nil {
		logger.Error("message", "oldest message state save failed", "chat_id", chatID, "message_id", oldestContiguousID, "error", err)
		return nil, err
	}
	if err := c.database.SetChatNewestContiguousID(chatID, newestContiguousID); err != nil {
		logger.Error("message", "newest message state save failed", "chat_id", chatID, "message_id", newestContiguousID, "error", err)
		return nil, err
	}

	logger.Success("message", "messages loaded from server", "chat_id", chatID, "before_id", beforeID, "count", len(messages))

	return messages, nil
}

func (c *BloomClient) fillMessagesGap(ctx context.Context, chatID, afterID, stopBeforeID int) bool {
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

		if err := c.database.SaveMessages(page); err != nil {
			logger.Warn("message", "message gap save failed", "chat_id", chatID, "count", len(page), "error", err)
			return false
		}

		cursor = page[len(page)-1].ID

		if err := c.database.SetChatNewestContiguousID(chatID, cursor); err != nil {
			logger.Warn("message", "message gap state save failed", "chat_id", chatID, "message_id", cursor, "error", err)
			return false
		}
	}

	logger.Success("message", "message gap filled", "chat_id", chatID, "after_id", afterID, "stop_before_id", stopBeforeID)

	return true
}

func (c *BloomClient) loadInitialMessages(ctx context.Context, chatID int) ([]domain.Message, error) {
	messages, err := c.getChatMessagesAfter(ctx, chatID, 0)
	if err != nil {
		logger.Warn("message", "initial messages load failed, using local cache", "chat_id", chatID, "error", err)
		return c.database.GetMessages(chatID, 0, 20)
	}

	if len(messages) == 0 {
		logger.Info("message", "no initial messages found", "chat_id", chatID)
		return messages, nil
	}

	if err := c.database.SaveMessages(messages); err != nil {
		logger.Error("message", "initial messages save failed", "chat_id", chatID, "count", len(messages), "error", err)
		return nil, err
	}

	oldestContiguousID, err := c.database.GetChatOldestContiguousID(chatID)
	if err != nil {
		logger.Error("message", "oldest message state load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	newestContiguousID, err := c.database.GetChatNewestContiguousID(chatID)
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

		newestContiguousID, err = c.database.GetChatNewestContiguousID(chatID)
		if err != nil {
			logger.Error("message", "newest message state load failed", "chat_id", chatID, "error", err)
			return nil, err
		}

		if gapFilled && newestMessageID > newestContiguousID {
			newestContiguousID = newestMessageID
		}
	}

	if err := c.database.SetChatOldestContiguousID(chatID, oldestContiguousID); err != nil {
		logger.Error("message", "oldest message state save failed", "chat_id", chatID, "message_id", oldestContiguousID, "error", err)
		return nil, err
	}
	if err := c.database.SetChatNewestContiguousID(chatID, newestContiguousID); err != nil {
		logger.Error("message", "newest message state save failed", "chat_id", chatID, "message_id", newestContiguousID, "error", err)
		return nil, err
	}

	logger.Success("message", "initial messages loaded", "chat_id", chatID, "count", len(messages))

	return messages, nil
}

func (c *BloomClient) loadMessagesAuto(ctx context.Context, chatID, beforeID int) ([]domain.Message, error) {
	localMessages, err := c.database.GetMessages(chatID, beforeID, 20)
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

func (c *BloomClient) sendMessage(ctx context.Context, chatID int, replyToID *int, content, clientMessageID string) (*domain.DecryptedMessageWithReply, error) {
	key := pendingSendHash(chatID, replyToValue(replyToID), content)

	c.sendMu.Lock()
	if inflight, ok := c.sendInflight[key]; ok {
		c.sendMu.Unlock()
		logger.Info("message", "send deduplicated", "chat_id", chatID, "reply_id", replyToValue(replyToID), "content_length", len(content))

		select {
		case <-inflight.done:
			return inflight.message, inflight.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	inflight := &inflightSend{done: make(chan struct{})}
	c.sendInflight[key] = inflight
	c.sendMu.Unlock()

	defer func() {
		close(inflight.done)

		c.sendMu.Lock()
		delete(c.sendInflight, key)
		c.sendMu.Unlock()
	}()

	inflight.message, inflight.err = c.sendMessageOnce(ctx, chatID, replyToID, content, clientMessageID)

	return inflight.message, inflight.err
}

func (c *BloomClient) sendMessageOnce(ctx context.Context, chatID int, replyToID *int, content, clientMessageID string) (*domain.DecryptedMessageWithReply, error) {
	logger.Info("message", "message send started", "chat_id", chatID, "reply_id", replyToValue(replyToID), "content_length", len(content))

	sendContent := c.prepareMessageContent(chatID, content)
	c.cancelLinkPreview(chatID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chat, err := c.getChatContext(ctx, chatID, creds.UserID)
	if err != nil {
		logger.Error("message", "chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chat == nil {
		logger.Warn("message", "chat not found", "chat_id", chatID)
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := getChatRecipient(&domain.Chat{
		RawChat: chat.RawChat,
	}, creds.UserID)
	if err != nil {
		logger.Warn("message", "chat recipient lookup failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		logger.Warn("message", "recipient identity failed", "chat_id", chatID, "user_id", recipient.ID, "error", err)
		return nil, fmt.Errorf("%w: failed to build recipient identity: %w", domain.ErrInvalidUserIdentity, err)
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("message", "user identity build failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	if clientMessageID == "" {
		clientMessageID, err = c.pendingClientMessageID(chatID, replyToID, sendContent)
		if err != nil {
			logger.Error("message", "client message id failed", "chat_id", chatID, "error", err)
			return nil, err
		}
	}

	message, err := c.messageManager.Send(ctx, clientMessageID, sendContent, chatID, replyToID, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", err)
		if rememberErr := c.rememberPendingSend(chatID, replyToID, sendContent, clientMessageID); rememberErr != nil {
			logger.Error("message", "pending send save failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", rememberErr)
			return nil, fmt.Errorf("%w: failed to remember pending send: %w", err, rememberErr)
		}
		if saveErr := c.database.SaveUnsentMessage(&domain.UnsentMessage{
			ChatID:          chatID,
			ReplyTo:         replyToID,
			Content:         sendContent,
			ClientMessageID: clientMessageID,
			CreatedAt:       time.Now().UTC(),
		}); saveErr != nil {
			logger.Error("message", "unsent message save failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", saveErr)
			return nil, fmt.Errorf("%w: failed to save unsent message: %w", err, saveErr)
		}
		if draftErr := c.database.DeleteDraft(chatID); draftErr != nil {
			logger.Warn("message", "draft delete after failed send failed", "chat_id", chatID, "error", draftErr)
		}
		return nil, err
	}

	if err := c.database.SaveMessage(message); err != nil {
		logger.Warn("message", "message save failed", "chat_id", chatID, "message_id", message.ID, "error", err)
	}

	lastIncomingID, err := c.database.GetLastIncomingMessageID(chatID, creds.UserID)
	if err != nil {
		logger.Warn("message", "last incoming message lookup failed", "chat_id", chatID, "error", err)
	} else if lastIncomingID > 0 {
		if _, err := c.MarkMessagesSeen(nil, chatID, []int{lastIncomingID}); err != nil {
			logger.Warn(
				"message",
				"mark last incoming message seen failed",
				"chat_id", chatID,
				"message_id", lastIncomingID,
				"error", err,
			)
		}
	}

	if err := c.forgetPendingSend(chatID, replyToID, sendContent); err != nil {
		logger.Error("message", "pending send delete failed", "chat_id", chatID, "message_id", message.ID, "error", err)
		return nil, err
	}

	if err := c.database.DeleteUnsentMessageByClientID(clientMessageID); err != nil {
		logger.Warn("message", "unsent message delete after send failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", err)
	}

	if err := c.database.DeleteDraft(chatID); err != nil {
		logger.Warn("message", "draft delete after send failed", "chat_id", chatID, "error", err)
	}

	c.notifyChatsUpdated()

	c.storeMediaKeysFromContent([]byte(sendContent))
	if message.ReplyToMessage != nil {
		c.storeMediaKeysFromContent(message.ReplyToMessage.Content)
	}

	var replyTo *domain.DecryptedMessage
	if message.ReplyToMessage != nil {
		replyContent, replyAttachments, replyPreview := mappers.DecodeMessageContent(message.ReplyToMessage.Content)
		replyTo = &domain.DecryptedMessage{
			ID:              message.ReplyToMessage.ID,
			ChatID:          chatID,
			Content:         replyContent,
			Attachments:     replyAttachments,
			Preview:         replyPreview,
			AuthorID:        message.ReplyToMessage.AuthorID,
			Timestamp:       message.ReplyToMessage.Timestamp,
			CreatedAt:       message.ReplyToMessage.CreatedAt,
			ThreadRootID:    message.ReplyToMessage.ThreadRootID,
			Thread:          message.ReplyToMessage.Thread,
			ClientMessageID: message.ReplyToMessage.ClientMessageID,
		}
	}

	messageContent, messageAttachments, messagePreview := mappers.DecodeMessageContent([]byte(sendContent))

	logger.Success("message", "message sent", "chat_id", chatID, "message_id", message.ID, "author_id", userIdentity.ID, "reply_id", replyToValue(replyToID))

	return &domain.DecryptedMessageWithReply{
		DecryptedMessage: domain.DecryptedMessage{
			ID:              message.ID,
			ChatID:          chatID,
			Content:         messageContent,
			Attachments:     messageAttachments,
			Preview:         messagePreview,
			AuthorID:        userIdentity.ID,
			Timestamp:       message.Timestamp,
			CreatedAt:       message.CreatedAt,
			ThreadRootID:    message.ThreadRootID,
			Thread:          message.Thread,
			ClientMessageID: clientMessageID,
		},
		ReplyTo: replyTo,
	}, nil
}

func (c *BloomClient) SendMessage(token *CancelToken, chatID int, replyToID int, content string) ([]byte, error) {
	return c.sendMessageJSON(token, chatID, replyToID, content, "")
}

func (c *BloomClient) SendMessageWithClientID(
	token *CancelToken,
	chatID int,
	replyToID int,
	content string,
	clientMessageID string,
) ([]byte, error) {
	return c.sendMessageJSON(token, chatID, replyToID, content, clientMessageID)
}

func (c *BloomClient) sendMessageJSON(
	token *CancelToken,
	chatID int,
	replyToID int,
	content string,
	clientMessageID string,
) ([]byte, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Info("message", "sending message", "chat_id", chatID, "reply_id", replyToID, "content_length", len(content))

	var replyToPtr *int
	if replyToID >= 0 {
		replyToPtr = &replyToID
	}

	message, err := c.sendMessage(token.context(), chatID, replyToPtr, content, clientMessageID)
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "reply_id", replyToID, "error", err)
		return nil, err
	}

	messageJSON, err := json.Marshal(message)
	if err != nil {
		logger.Error("message", "message marshal failed", "chat_id", chatID, "message_id", message.ID, "error", err)
		return nil, err
	}

	logger.Success("message", "message send completed", "chat_id", chatID, "message_id", message.ID, "reply_id", replyToID)

	return messageJSON, nil
}

func (c *BloomClient) applyPeerSeen(chatID int, messages []domain.DecryptedMessageWithReply) {
	if len(messages) == 0 {
		return
	}

	creds, err := c.getCredentials()
	if err != nil {
		logger.Warn("message", "peer read state credentials load failed", "chat_id", chatID, "error", err)
		return
	}

	chat, err := c.database.GetChat(chatID, creds.UserID)
	if err != nil {
		logger.Warn("message", "peer read state load failed", "chat_id", chatID, "error", err)
		return
	}
	if chat == nil || chat.PeerLastReadMessageID <= 0 || chat.PeerLastReadAt == nil {
		return
	}

	seenAt := chat.PeerLastReadAt.UTC()
	for i := range messages {
		if messages[i].AuthorID != creds.UserID || messages[i].ID <= 0 {
			continue
		}
		if messages[i].ID > chat.PeerLastReadMessageID {
			continue
		}

		at := seenAt
		messages[i].SeenAt = &at
	}
}

func (c *BloomClient) LoadMessages(token *CancelToken, sourceType string, chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	messages, err := c.loadMessages(token, sourceType, chatID, beforeID)
	if err != nil {
		return nil, err
	}

	c.applyPeerSeen(chatID, messages)

	return messages, nil
}

func (c *BloomClient) loadMessages(token *CancelToken, sourceType string, chatID, beforeID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.getCredentials(); err != nil {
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
		messages, err := c.loadInitialMessages(token.context(), chatID)
		if err != nil {
			logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
			return nil, err
		}

		decrypted := mappers.MapDomainMessagesToDecrypted(messages)
		logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))
		return decrypted, nil
	}

	if sourceType == "server" {
		messages, err := c.loadMessagesFromServer(token.context(), chatID, beforeID)
		if err != nil {
			logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
			return nil, err
		}

		decrypted := mappers.MapDomainMessagesToDecrypted(messages)
		logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))
		return decrypted, nil
	}

	messages, err := c.loadMessagesAuto(token.context(), chatID, beforeID)
	if err != nil {
		logger.Error("message", "messages load failed", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "error", err)
		return nil, err
	}

	decrypted := mappers.MapDomainMessagesToDecrypted(messages)
	logger.Success("message", "messages loaded", "chat_id", chatID, "source", sourceType, "before_id", beforeID, "count", len(decrypted))

	return decrypted, nil
}

func (c *BloomClient) SyncMessages(token *CancelToken, chatID, afterID int) ([]domain.DecryptedMessageWithReply, error) {
	messages, err := c.syncMessages(token, chatID, afterID)
	if err != nil {
		return nil, err
	}

	c.applyPeerSeen(chatID, messages)

	return messages, nil
}

func (c *BloomClient) syncMessages(token *CancelToken, chatID, afterID int) ([]domain.DecryptedMessageWithReply, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("message", "messages sync failed", "chat_id", chatID, "after_id", afterID, "error", err)
		return nil, err
	}

	logger.Info("message", "syncing messages", "chat_id", chatID, "after_id", afterID)

	if afterID <= 0 {
		messages, err := c.loadInitialMessages(token.context(), chatID)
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
		page, err := c.getChatMessagesAfter(token.context(), chatID, cursor)
		if err != nil {
			logger.Error("message", "messages sync page failed", "chat_id", chatID, "after_id", cursor, "error", err)
			return nil, err
		}
		if len(page) == 0 {
			break
		}

		if err := c.database.SaveMessages(page); err != nil {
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

func (c *BloomClient) LoadMessagesJSON(token *CancelToken, sourceType string, chatID, beforeID int) ([]byte, error) {
	messages, err := c.LoadMessages(token, sourceType, chatID, beforeID)
	if err != nil {
		return nil, err
	}
	if messages == nil {
		messages = []domain.DecryptedMessageWithReply{}
	}
	return json.Marshal(messages)
}

func (c *BloomClient) SyncMessagesJSON(token *CancelToken, chatID, afterID int) ([]byte, error) {
	messages, err := c.SyncMessages(token, chatID, afterID)
	if err != nil {
		return nil, err
	}
	if messages == nil {
		messages = []domain.DecryptedMessageWithReply{}
	}
	return json.Marshal(messages)
}

func (c *BloomClient) LoadThreadMessages(token *CancelToken, chatID, messageID, beforeID, afterID, count int) ([]byte, error) {
	ctx := token.context()
	if count <= 0 {
		count = 20
	}

	chat, userIdentity, recipientIdentity, err := c.getChatMessageContext(ctx, chatID)
	if err != nil {
		logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	rootID, err := c.database.GetMessageThreadRootID(messageID)
	if err != nil {
		logger.Error("message", "thread root load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	if rootID <= 0 {
		page, err := c.loadThreadMessagesFromServer(ctx, chatID, messageID, 0, 0, count, chat, userIdentity, recipientIdentity)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
		if len(page.Messages) == 0 {
			return json.Marshal([]domain.DecryptedMessageWithReply{})
		}
		rootID = page.Messages[0].ID
		c.updateThreadReached(rootID, 0, 0, page.HasBefore, page.HasAfter)
	}

	messages, err := c.database.GetThreadMessages(rootID, beforeID, afterID, count)
	if err != nil {
		logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	topReached, bottomReached := c.getThreadReached(rootID)
	needFetch := len(messages) < count
	if beforeID > 0 {
		needFetch = needFetch && !topReached
	} else if afterID > 0 {
		needFetch = needFetch && !bottomReached
	} else {
		needFetch = needFetch && (!topReached || !bottomReached)
	}

	if len(messages) == 0 && beforeID <= 0 && afterID <= 0 {
		needFetch = true
	}

	if needFetch {
		page, err := c.loadThreadMessagesFromServer(ctx, chatID, messageID, beforeID, afterID, count, chat, userIdentity, recipientIdentity)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
		c.updateThreadReached(rootID, beforeID, afterID, page.HasBefore, page.HasAfter)

		messages, err = c.database.GetThreadMessages(rootID, beforeID, afterID, count)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
	}

	if beforeID <= 0 && afterID <= 0 {
		hasRoot := false
		for i := range messages {
			if messages[i].ID == rootID {
				hasRoot = true
				break
			}
		}

		if !hasRoot {
			root, err := c.database.GetMessage(rootID)
			if err != nil {
				logger.Error("message", "thread root load failed", "chat_id", chatID, "message_id", rootID, "error", err)
				return nil, err
			}
			if root != nil {
				messages = append(messages, *root)
			}
		}
	}

	sort.SliceStable(messages, func(i, j int) bool {
		return messages[i].ID < messages[j].ID
	})

	c.storeMediaKeysFromMessages(messages)

	decrypted := mappers.MapDomainMessagesToDecrypted(messages)
	c.applyPeerSeen(chatID, decrypted)

	if decrypted == nil {
		decrypted = []domain.DecryptedMessageWithReply{}
	}

	threadJSON, err := json.Marshal(decrypted)
	if err != nil {
		logger.Error("message", "thread messages marshal failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	logger.Success("message", "thread messages loaded", "chat_id", chatID, "message_id", messageID, "count", len(decrypted))

	return threadJSON, nil
}

func (c *BloomClient) getThreadReached(rootID int) (bool, bool) {
	c.threadReachedMu.Lock()
	defer c.threadReachedMu.Unlock()

	state := c.threadReached[rootID]
	return state.top, state.bottom
}

func (c *BloomClient) updateThreadReached(rootID, beforeID, afterID int, hasBefore, hasAfter bool) {
	c.threadReachedMu.Lock()
	defer c.threadReachedMu.Unlock()

	if c.threadReached == nil {
		c.threadReached = make(map[int]threadReachedState)
	}

	state := c.threadReached[rootID]
	switch {
	case beforeID > 0:
		state.top = !hasBefore
	case afterID > 0:
		state.bottom = !hasAfter
	default:
		state.top = !hasBefore
		state.bottom = !hasAfter
	}
	c.threadReached[rootID] = state
}

func (c *BloomClient) loadThreadMessagesFromServer(
	ctx context.Context,
	chatID int,
	messageID int,
	beforeID int,
	afterID int,
	count int,
	chat *domain.ChatWithKeys,
	userIdentity *identity.User,
	recipientIdentity *identity.User,
) (*messageManager.ThreadPage, error) {
	page, err := c.messageManager.GetThreadMessages(
		ctx,
		chatID,
		messageID,
		beforeID,
		afterID,
		count,
		chat.ChatKey,
		chat.SyncKey,
		userIdentity,
		recipientIdentity,
	)
	if err != nil {
		return nil, err
	}

	if len(page.Messages) == 0 {
		return page, nil
	}

	if err := c.database.SaveMessages(page.Messages); err != nil {
		return nil, err
	}

	return page, nil
}

func (c *BloomClient) RegisterMessagesListener(listener MessagesListener) {
	c.listenerMu.Lock()
	c.messagesListener = listener
	c.listenerMu.Unlock()

	logger.Info("message", "messages listener registered")
}

func (c *BloomClient) UnregisterMessagesListener() {
	c.listenerMu.Lock()
	c.messagesListener = nil
	c.listenerMu.Unlock()

	logger.Info("message", "messages listener unregistered")
}
