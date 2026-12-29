package chat

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) DeleteChat(token *core.CancelToken, chatID int, scope string) ([]byte, error) {
	logger.Info("chat", "deleting chat", "chat_id", chatID, "scope", scope)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("chat", "chat delete failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	result, err := c.runtime.ChatManager.DeleteChat(token.Context(), chatID, scope)
	if err != nil {
		logger.Error("chat", "chat delete failed", "chat_id", chatID, "scope", scope, "error", err)
		return nil, err
	}

	if scope == "everyone" {
		if err := c.runtime.Database.DeleteChat(chatID); err != nil {
			logger.Warn("chat", "chat local delete failed", "chat_id", chatID, "error", err)
		}
		if err := c.runtime.Database.ClearChatDeletion(chatID); err != nil {
			logger.Warn("chat", "chat deletion clear failed", "chat_id", chatID, "error", err)
		}
	} else {
		if err := c.runtime.Database.DeleteChatForSelf(chatID); err != nil {
			logger.Warn("chat", "chat local delete failed", "chat_id", chatID, "error", err)
		}
	}

	c.NotifyChatsUpdated()

	resultProto, err := protocol.Marshal(mappers.MapChatDeletedEventToProto(result))
	if err != nil {
		logger.Error("chat", "chat delete marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat deleted", "chat_id", chatID, "scope", scope, "for_everyone", result.ForEveryone)

	return resultProto, nil
}
