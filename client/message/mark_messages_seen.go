package message

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) filterMessagesToMarkSeen(chat *domain.ChatWithKeys, chatID int, messageIDs []int, userID string) []int {
	if chat == nil {
		return nil
	}

	var filtered []int

	for _, messageID := range messageIDs {
		message, err := c.runtime.Database.GetMessage(messageID)
		if err != nil {
			logger.Warn("seen", "message lookup failed", "message_id", messageID, "error", err)
			continue
		}
		if message == nil {
			continue
		}

		if message.ChatID != chatID || message.AuthorID == userID || message.ID <= chat.LastReadMessageID {
			continue
		}

		filtered = append(filtered, messageID)
	}

	return filtered
}

func (c *MessageClient) MarkMessagesSeen(token *core.CancelToken, chatID int, messageIDs []int) ([]byte, error) {
	logger.Info("seen", "marking messages seen", "chat_id", chatID, "count", len(messageIDs))

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("seen", "mark seen failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chat, err := c.runtime.Database.GetChat(chatID, creds.UserID)
	if err != nil {
		logger.Error("seen", "chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	filtered := c.filterMessagesToMarkSeen(chat, chatID, messageIDs, creds.UserID)
	logger.Info("seen", "messages filtered", "chat_id", chatID, "requested", len(messageIDs), "filtered", len(filtered))

	if len(filtered) == 0 {
		if chat != nil {
			unreadCount, err := c.runtime.Database.CountUnreadMessages(chatID, creds.UserID, chat.LastReadMessageID)
			if err != nil {
				logger.Warn("seen", "local unread recount failed", "chat_id", chatID, "error", err)
			} else if err := c.runtime.Database.SetChatUnreadCount(chatID, unreadCount); err != nil {
				logger.Warn("seen", "local unread save failed", "chat_id", chatID, "error", err)
			} else {
				c.runtime.Chat.NotifyChatsUpdated()
			}
		}
		logger.Info("seen", "nothing to mark seen", "chat_id", chatID)
		return protocol.Marshal(&protocol.MarkMessagesSeenResponse{ChatId: int64(chatID)})
	}

	seen, err := c.runtime.MessageManager.Seen(token.Context(), chatID, filtered)
	if err != nil {
		logger.Error("seen", "mark seen failed", "chat_id", chatID, "count", len(filtered), "error", err)
		return nil, err
	}

	unreadCount := 0
	if chat != nil {
		unreadCount = chat.UnreadCount - len(seen.Messages)
	}

	localUnread, err := c.runtime.Database.CountUnreadMessages(seen.ChatID, creds.UserID, seen.LastReadMessageID)
	if err != nil {
		logger.Warn("seen", "local unread recount failed", "chat_id", seen.ChatID, "error", err)
	} else {
		unreadCount = localUnread
	}

	if err := c.runtime.Database.AdvanceChatReadState(seen.ChatID, seen.LastReadMessageID, seen.SeenAt, unreadCount); err != nil {
		logger.Warn("seen", "local read state update failed", "chat_id", seen.ChatID, "last_read_message_id", seen.LastReadMessageID, "error", err)
	}

	c.runtime.Chat.NotifyChatsUpdated()

	seenProto, err := protocol.Marshal(mappers.MapMarkMessagesSeenResponseToProto(seen))
	if err != nil {
		logger.Error("seen", "seen marshal failed", "chat_id", seen.ChatID, "error", err)
		return nil, err
	}

	logger.Success("seen", "messages marked seen", "chat_id", seen.ChatID, "count", len(seen.Messages), "last_read_message_id", seen.LastReadMessageID)

	return seenProto, nil
}

func (c *MessageClient) MarkMessagesSeenProto(token *core.CancelToken, chatID int, messageIDsProto []byte) ([]byte, error) {
	var payload protocol.MessageIDList
	if err := protocol.Unmarshal(messageIDsProto, &payload); err != nil {
		return nil, err
	}
	messageIDs := make([]int, 0, len(payload.MessageIds))
	for _, messageID := range payload.MessageIds {
		messageIDs = append(messageIDs, int(messageID))
	}
	return c.MarkMessagesSeen(token, chatID, messageIDs)
}
