package message

import (
	"context"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) sendMessage(ctx context.Context, chatID int, replyToID *int, content, clientMessageID string) (*domain.DecryptedMessageWithReply, error) {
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

func (c *MessageClient) sendMessageOnce(ctx context.Context, chatID int, replyToID *int, content, clientMessageID string) (*domain.DecryptedMessageWithReply, error) {
	logger.Info("message", "message send started", "chat_id", chatID, "reply_id", replyToValue(replyToID), "content_length", len(content))

	sendContent := c.runtime.Preview.PrepareMessageContent(chatID, content)
	c.runtime.Preview.CancelLinkPreviewState(chatID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chat, err := c.runtime.Chat.GetChatContext(ctx, chatID, creds.UserID)
	if err != nil {
		logger.Error("message", "chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chat == nil {
		logger.Warn("message", "chat not found", "chat_id", chatID)
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := c.runtime.Chat.GetChatRecipient(&domain.Chat{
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

	message, err := c.runtime.MessageManager.Send(ctx, clientMessageID, sendContent, chatID, replyToID, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", err)
		if rememberErr := c.rememberPendingSend(chatID, replyToID, sendContent, clientMessageID); rememberErr != nil {
			logger.Error("message", "pending send save failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", rememberErr)
			return nil, fmt.Errorf("%w: failed to remember pending send: %w", err, rememberErr)
		}
		if saveErr := c.runtime.Database.SaveUnsentMessage(&domain.UnsentMessage{
			ChatID:          chatID,
			ReplyTo:         replyToID,
			Content:         sendContent,
			ClientMessageID: clientMessageID,
			CreatedAt:       time.Now().UTC(),
		}); saveErr != nil {
			logger.Error("message", "unsent message save failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", saveErr)
			return nil, fmt.Errorf("%w: failed to save unsent message: %w", err, saveErr)
		}
		if draftErr := c.runtime.Database.DeleteDraft(chatID); draftErr != nil {
			logger.Warn("message", "draft delete after failed send failed", "chat_id", chatID, "error", draftErr)
		}
		return nil, err
	}

	if err := c.runtime.Database.SaveMessage(message); err != nil {
		logger.Warn("message", "message save failed", "chat_id", chatID, "message_id", message.ID, "error", err)
	}

	lastIncomingID, err := c.runtime.Database.GetLastIncomingMessageID(chatID, creds.UserID)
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

	if err := c.runtime.Database.DeleteUnsentMessageByClientID(clientMessageID); err != nil {
		logger.Warn("message", "unsent message delete after send failed", "chat_id", chatID, "client_message_id", clientMessageID, "error", err)
	}

	if err := c.runtime.Database.DeleteDraft(chatID); err != nil {
		logger.Warn("message", "draft delete after send failed", "chat_id", chatID, "error", err)
	}

	c.runtime.Chat.NotifyChatsUpdated()

	c.runtime.Media.StoreMediaKeysFromContent([]byte(sendContent))
	if message.ReplyToMessage != nil {
		c.runtime.Media.StoreMediaKeysFromContent(message.ReplyToMessage.Content)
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

func (c *MessageClient) SendMessage(token *core.CancelToken, chatID int, replyToID int, content string) ([]byte, error) {
	return c.sendMessageProto(token, chatID, replyToID, content, "")
}

func (c *MessageClient) SendMessageWithClientID(
	token *core.CancelToken,
	chatID int,
	replyToID int,
	content string,
	clientMessageID string,
) ([]byte, error) {
	return c.sendMessageProto(token, chatID, replyToID, content, clientMessageID)
}

func (c *MessageClient) sendMessageProto(
	token *core.CancelToken,
	chatID int,
	replyToID int,
	content string,
	clientMessageID string,
) ([]byte, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Info("message", "sending message", "chat_id", chatID, "reply_id", replyToID, "content_length", len(content))

	var replyToPtr *int
	if replyToID >= 0 {
		replyToPtr = &replyToID
	}

	message, err := c.sendMessage(token.Context(), chatID, replyToPtr, content, clientMessageID)
	if err != nil {
		logger.Error("message", "message send failed", "chat_id", chatID, "reply_id", replyToID, "error", err)
		return nil, err
	}

	messageProto, err := protocol.Marshal(mappers.MapDecryptedMessageWithReplyToProto(message))
	if err != nil {
		logger.Error("message", "message marshal failed", "chat_id", chatID, "message_id", message.ID, "error", err)
		return nil, err
	}

	logger.Success("message", "message send completed", "chat_id", chatID, "message_id", message.ID, "reply_id", replyToID)

	return messageProto, nil
}

func (c *MessageClient) applyPeerSeen(chatID int, messages []domain.DecryptedMessageWithReply) {
	if len(messages) == 0 {
		return
	}

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Warn("message", "peer read state credentials load failed", "chat_id", chatID, "error", err)
		return
	}

	chat, err := c.runtime.Database.GetChat(chatID, creds.UserID)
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

func (c *MessageClient) SendMessageProto(token *core.CancelToken, chatID, replyToID int, content, clientMessageID string) ([]byte, error) {
	return c.sendMessageProto(token, chatID, replyToID, content, clientMessageID)
}
