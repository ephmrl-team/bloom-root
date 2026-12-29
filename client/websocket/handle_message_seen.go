package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *WebSocketClient) handleMessageSeenEvent(messageSeenEvent *MessageSeenEvent) {
	if messageSeenEvent == nil || messageSeenEvent.ChatID == 0 || len(messageSeenEvent.Messages) == 0 {
		logger.Warn("websocket", "message.seen ignored", "reason", "invalid event")
		return
	}

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("websocket", "message.seen credentials load failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		return
	}

	if messageSeenEvent.UserID == creds.UserID {
		unreadCount := 0
		if chat, err := c.runtime.Database.GetChat(messageSeenEvent.ChatID, creds.UserID); err == nil && chat != nil {
			unreadCount = chat.UnreadCount - len(messageSeenEvent.Messages)
		}

		localUnread, err := c.runtime.Database.CountUnreadMessages(messageSeenEvent.ChatID, creds.UserID, messageSeenEvent.LastReadMessageID)
		if err != nil {
			logger.Warn("websocket", "message.seen unread recount failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		} else {
			unreadCount = localUnread
		}

		if err := c.runtime.Database.AdvanceChatReadState(messageSeenEvent.ChatID, messageSeenEvent.LastReadMessageID, messageSeenEvent.SeenAt, unreadCount); err != nil {
			logger.Error("websocket", "message.seen read state update failed", "chat_id", messageSeenEvent.ChatID, "last_read_message_id", messageSeenEvent.LastReadMessageID, "error", err)
			return
		}
	} else {
		// The peer read our messages: remember it locally so the receipts survive a reload,
		// because the server does not replay message.seen events in message history.
		if err := c.runtime.Database.AdvanceChatPeerReadState(messageSeenEvent.ChatID, messageSeenEvent.LastReadMessageID, messageSeenEvent.SeenAt); err != nil {
			logger.Warn("websocket", "message.seen peer read state update failed", "chat_id", messageSeenEvent.ChatID, "last_read_message_id", messageSeenEvent.LastReadMessageID, "error", err)
		}
	}

	messagesSeenProto, err := protocol.Marshal(mappers.MapMarkMessagesSeenResponseToProto(&domain.MarkMessagesSeenResponse{
		Type:              messageSeenEvent.Type,
		UserID:            messageSeenEvent.UserID,
		ChatID:            messageSeenEvent.ChatID,
		SeenAt:            messageSeenEvent.SeenAt,
		LastReadMessageID: messageSeenEvent.LastReadMessageID,
		Messages:          messageSeenEvent.Messages,
	}))
	if err != nil {
		logger.Error("websocket", "message.seen marshal failed", "chat_id", messageSeenEvent.ChatID, "error", err)
		return
	}

	c.runtime.Message.NotifyMessagesSeen(messagesSeenProto)

	logger.Success("websocket", "message.seen applied", "chat_id", messageSeenEvent.ChatID, "user_id", messageSeenEvent.UserID, "count", len(messageSeenEvent.Messages), "last_read_message_id", messageSeenEvent.LastReadMessageID)

	c.runtime.Chat.NotifyChatsUpdated()
}
