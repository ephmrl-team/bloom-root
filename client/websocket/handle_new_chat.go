package websocket

import (
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *WebSocketClient) handleNewChatEvent(chatEvent *ChatNewEvent) {
	if chatEvent == nil {
		logger.Warn("websocket", "chat.new ignored", "reason", "nil event")
		return
	}

	chat := chatEvent.Chat

	logger.Info("websocket", "chat.new handling", "chat_id", chat.ID, "chat_type", chatEvent.ChatType)

	if chat.Handshake == nil && chatEvent.Handshake != nil {
		chat.Handshake = chatEvent.Handshake
	}

	creds, err := c.runtime.Session.LoadCredentials()
	if err != nil {
		logger.Error("websocket", "chat.new credentials load failed", "chat_id", chat.ID, "error", err)
		return
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("websocket", "chat.new identity conversion failed", "chat_id", chat.ID, "error", err)
		return
	}

	if existing, err := c.runtime.Database.GetChat(chat.ID, creds.UserID); err == nil && existing != nil && len(existing.ChatKey) > 0 {
		if recipient := c.runtime.Chat.GetChatOtherMember(&chat, creds.UserID); recipient != nil {
			if err := c.runtime.Database.SaveUser(recipient); err != nil {
				logger.Error("websocket", "chat.new recipient save failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			}
		}
		logger.Info("websocket", "chat.new already exists", "chat_id", chat.ID)
		c.runtime.Chat.NotifyChatsUpdated()
		return
	}

	chatType := chatEvent.ChatType

	switch chatType {
	case "private":
		recipient, err := c.runtime.Chat.GetChatRecipient(&chat, creds.UserID)
		if err != nil {
			logger.Error("websocket", "chat.new recipient lookup failed", "chat_id", chat.ID, "error", err)
			return
		}

		recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
		if err != nil {
			logger.Error("websocket", "chat.new recipient identity conversion failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			return
		}

		handshakePayload, err := mappers.DecodeHandshake(chat.Handshake)
		if err != nil {
			logger.Error("websocket", "chat.new handshake decode failed", "chat_id", chat.ID, "error", err)
			return
		}

		secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
		if err != nil {
			logger.Error("websocket", "chat.new secret keys unmap failed", "chat_id", chat.ID, "error", err)
			return
		}
		defer secretKeys.Wipe()

		chatKey, syncKey, err := identity.FinalizeKeyExchange(handshakePayload, userIdentity, secretKeys, recipientIdentity, nil, true)
		if err != nil {
			chatKey, syncKey, err = identity.FinalizeKeyExchange(handshakePayload, recipientIdentity, nil, userIdentity, secretKeys, false)
			if err != nil {
				logger.Error("websocket", "chat.new key exchange failed", "chat_id", chat.ID, "error", err)
				return
			}
		}

		err = c.runtime.Database.SaveChat(chat, chatKey, syncKey)
		if err != nil {
			logger.Error("websocket", "chat.new save failed", "chat_id", chat.ID, "error", err)
			return
		}

		if err := c.runtime.Database.SaveUser(recipient); err != nil {
			logger.Error("websocket", "chat.new recipient save failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
		}
	case "group":
		if chat.Members != nil && len(*chat.Members) > 0 {
			if err := c.runtime.Database.SaveUsers(*chat.Members); err != nil {
				logger.Error("websocket", "chat.new group members save failed", "chat_id", chat.ID, "count", len(*chat.Members), "error", err)
			}
		}
		logger.Info("websocket", "group chat ignored", "chat_id", chat.ID)
		c.runtime.Chat.NotifyChatsUpdated()
		return
	default:
		logger.Warn("websocket", "chat.new unsupported type", "chat_id", chat.ID, "chat_type", chatType)
		return
	}

	logger.Success("websocket", "chat.new applied", "chat_id", chat.ID, "chat_type", chatType)
	c.runtime.Chat.NotifyChatsUpdated()
}
