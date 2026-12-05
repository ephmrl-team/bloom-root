package client

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *BloomClient) filterMessagesToMarkSeen(chat *domain.ChatWithKeys, chatID int, messageIDs []int, userID string) []int {
	if chat == nil {
		return nil
	}

	var filtered []int

	for _, messageID := range messageIDs {
		message, err := c.database.GetMessage(messageID)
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

func (c *BloomClient) MarkMessagesSeen(token *CancelToken, chatID int, messageIDs []int) ([]byte, error) {
	logger.Info("seen", "marking messages seen", "chat_id", chatID, "count", len(messageIDs))

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("seen", "mark seen failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chat, err := c.database.GetChat(chatID, creds.UserID)
	if err != nil {
		logger.Error("seen", "chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	filtered := c.filterMessagesToMarkSeen(chat, chatID, messageIDs, creds.UserID)
	logger.Info("seen", "messages filtered", "chat_id", chatID, "requested", len(messageIDs), "filtered", len(filtered))

	if len(filtered) == 0 {
		if chat != nil {
			unreadCount, err := c.database.CountUnreadMessages(chatID, creds.UserID, chat.LastReadMessageID)
			if err != nil {
				logger.Warn("seen", "local unread recount failed", "chat_id", chatID, "error", err)
			} else if err := c.database.SetChatUnreadCount(chatID, unreadCount); err != nil {
				logger.Warn("seen", "local unread save failed", "chat_id", chatID, "error", err)
			} else {
				c.notifyChatsUpdated()
			}
		}
		logger.Info("seen", "nothing to mark seen", "chat_id", chatID)
		return []byte("[]"), nil
	}

	seen, err := c.messageManager.Seen(token.context(), chatID, filtered)
	if err != nil {
		logger.Error("seen", "mark seen failed", "chat_id", chatID, "count", len(filtered), "error", err)
		return nil, err
	}

	unreadCount := 0
	if chat != nil {
		unreadCount = chat.UnreadCount - len(seen.Messages)
	}

	localUnread, err := c.database.CountUnreadMessages(seen.ChatID, creds.UserID, seen.LastReadMessageID)
	if err != nil {
		logger.Warn("seen", "local unread recount failed", "chat_id", seen.ChatID, "error", err)
	} else {
		unreadCount = localUnread
	}

	if err := c.database.AdvanceChatReadState(seen.ChatID, seen.LastReadMessageID, seen.SeenAt, unreadCount); err != nil {
		logger.Warn("seen", "local read state update failed", "chat_id", seen.ChatID, "last_read_message_id", seen.LastReadMessageID, "error", err)
	}

	c.notifyChatsUpdated()

	seenJSON, err := json.Marshal(seen)
	if err != nil {
		logger.Error("seen", "seen marshal failed", "chat_id", seen.ChatID, "error", err)
		return nil, err
	}

	logger.Success("seen", "messages marked seen", "chat_id", seen.ChatID, "count", len(seen.Messages), "last_read_message_id", seen.LastReadMessageID)

	return seenJSON, nil
}

func (c *BloomClient) MarkMessagesSeenJSON(token *CancelToken, chatID int, messageIDsJSON string) ([]byte, error) {
	var messageIDs []int
	if err := json.Unmarshal([]byte(messageIDsJSON), &messageIDs); err != nil {
		return nil, err
	}
	return c.MarkMessagesSeen(token, chatID, messageIDs)
}

func (c *BloomClient) RegisterMessagesSeenListener(listener MessagesSeenListener) {
	c.listenerMu.Lock()
	c.messagesSeenListener = listener
	c.listenerMu.Unlock()

	logger.Info("seen", "messages seen listener registered")
}

func (c *BloomClient) UnregisterMessagesSeenListener() {
	c.listenerMu.Lock()
	c.messagesSeenListener = nil
	c.listenerMu.Unlock()

	logger.Info("seen", "messages seen listener unregistered")
}
