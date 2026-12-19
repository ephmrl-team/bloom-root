package client

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *BloomClient) DeleteChat(token *CancelToken, chatID int, scope string) ([]byte, error) {
	logger.Info("chat", "deleting chat", "chat_id", chatID, "scope", scope)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("chat", "chat delete failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	result, err := c.chatManager.DeleteChat(token.context(), chatID, scope)
	if err != nil {
		logger.Error("chat", "chat delete failed", "chat_id", chatID, "scope", scope, "error", err)
		return nil, err
	}

	if scope == "everyone" {
		if err := c.database.DeleteChat(chatID); err != nil {
			logger.Warn("chat", "chat local delete failed", "chat_id", chatID, "error", err)
		}
		if err := c.database.ClearChatDeletion(chatID); err != nil {
			logger.Warn("chat", "chat deletion clear failed", "chat_id", chatID, "error", err)
		}
	} else {
		if err := c.database.DeleteChatForSelf(chatID); err != nil {
			logger.Warn("chat", "chat local delete failed", "chat_id", chatID, "error", err)
		}
	}

	c.notifyChatsUpdated()

	resultJSON, err := json.Marshal(result)
	if err != nil {
		logger.Error("chat", "chat delete marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat deleted", "chat_id", chatID, "scope", scope, "for_everyone", result.ForEveryone)

	return resultJSON, nil
}
