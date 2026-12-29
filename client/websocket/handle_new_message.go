package websocket

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *WebSocketClient) handleNewMessageEvent(messageEvent *MessageNewEvent) {
	if messageEvent == nil || messageEvent.RawMessageWithReply == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "nil event")
		return
	}

	if existing, err := c.runtime.Database.GetMessage(messageEvent.ID); err != nil {
		logger.Error("websocket", "message.new lookup failed", "message_id", messageEvent.ID, "error", err)
		return
	} else if existing != nil {
		logger.Info("websocket", "message.new already exists", "message_id", messageEvent.ID)
		return
	}

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("websocket", "message.new credentials load failed", "message_id", messageEvent.ID, "error", err)
		return
	}

	chat, err := c.runtime.Chat.GetChatContext(context.Background(), messageEvent.ChatID, creds.UserID)
	if err != nil {
		logger.Error("websocket", "message.new chat load failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}
	if chat == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "chat not found", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID)
		return
	}

	recipient, err := c.runtime.Chat.GetChatRecipient(&domain.Chat{
		RawChat: chat.RawChat,
	}, creds.UserID)
	if err != nil {
		logger.Error("websocket", "message.new recipient lookup failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		logger.Error("websocket", "message.new recipient identity conversion failed", "message_id", messageEvent.ID, "user_id", recipient.ID, "error", err)
		return
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("websocket", "message.new identity conversion failed", "message_id", messageEvent.ID, "error", err)
		return
	}

	decryptedMessage, err := c.runtime.MessageManager.DecryptMessage(messageEvent.RawMessageWithReply, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
	if err != nil {
		logger.Error("websocket", "message.new decryption failed", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID, "error", err)
		return
	}
	if decryptedMessage == nil {
		logger.Warn("websocket", "message.new ignored", "reason", "decrypted message is nil", "message_id", messageEvent.ID, "chat_id", messageEvent.ChatID)
		return
	}

	var replyToMessage *domain.MessageWithDecryptedData
	if messageEvent.ReplyTo != nil {
		decryptedReply, err := c.runtime.MessageManager.DecryptMessage(&domain.RawMessageWithReply{
			RawMessage: *messageEvent.ReplyTo,
		}, chat.ChatKey, chat.SyncKey, userIdentity, recipientIdentity)
		if err != nil || decryptedReply == nil {
			logger.Warn("websocket", "message.new reply decryption failed", "message_id", messageEvent.ID, "reply_id", messageEvent.ReplyTo.ID, "error", err)
			messageEvent.RawMessageWithReply.ReplyTo = nil
			messageEvent.RawMessageWithReply.ReplyToMessage = nil
		} else {
			replyToMessage = &domain.MessageWithDecryptedData{
				RawMessageWithReply: domain.RawMessageWithReply{
					RawMessage: *messageEvent.ReplyTo,
				},
				Message: *decryptedReply,
			}
		}
	}

	msg := domain.Message{
		MessageWithDecryptedData: domain.MessageWithDecryptedData{
			RawMessageWithReply: *messageEvent.RawMessageWithReply,
			Message:             *decryptedMessage,
		},
		ReplyToMessage: replyToMessage,
	}

	c.runtime.Media.StoreMediaKeysFromMessage(&msg)

	err = c.runtime.Database.SaveMessage(&msg)
	if err != nil {
		logger.Error("websocket", "message.new save failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		return
	}

	if msg.AuthorID == creds.UserID {
		if err := c.runtime.Database.AdvanceChatReadState(msg.ChatID, msg.ID, time.Now(), 0); err != nil {
			logger.Warn("websocket", "message.new read state advance failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		}
	} else if msg.ID > chat.LastReadMessageID {
		unreadCount := chat.UnreadCount + 1
		if localUnread, err := c.runtime.Database.CountUnreadMessages(msg.ChatID, creds.UserID, chat.LastReadMessageID); err == nil && localUnread > unreadCount {
			unreadCount = localUnread
		}
		if err := c.runtime.Database.SetChatUnreadCount(msg.ChatID, unreadCount); err != nil {
			logger.Warn("websocket", "message.new unread save failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		}
	}

	decryptedWithReply := mappers.MapDomainMessageToDecrypted(&msg)
	messageProto, err := protocol.Marshal(mappers.MapDecryptedMessageWithReplyToProto(&decryptedWithReply))
	if err != nil {
		logger.Error("websocket", "message.new marshal failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
		return
	}

	c.runtime.Message.NotifyNewMessage(messageProto)

	logger.Success("websocket", "message.new applied", "message_id", msg.ID, "chat_id", msg.ChatID, "author_id", msg.AuthorID)

	c.runtime.Chat.NotifyChatsUpdated()
}
