package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *ChatClient) GetChatContext(ctx context.Context, chatID int, userID string) (*domain.ChatWithKeys, error) {
	chat, err := c.runtime.Database.GetChat(chatID, userID)
	if err != nil {
		logger.Error("chat", "chat cache lookup failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chat != nil {
		logger.Info("chat", "chat cache hit", "chat_id", chatID)
		return chat, nil
	}

	creds, err := c.runtime.Session.LoadCredentials()
	if err != nil {
		logger.Error("chat", "credentials load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("chat", "user identity build failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	remoteChat, err := c.runtime.ChatManager.GetChat(ctx, chatID)
	if err != nil {
		logger.Error("chat", "remote chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if remoteChat == nil {
		logger.Warn("chat", "remote chat not found", "chat_id", chatID)
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := getChatRecipient(remoteChat, creds.UserID)
	if err != nil {
		logger.Warn("chat", "chat recipient lookup failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		logger.Warn("chat", "recipient identity failed", "chat_id", chatID, "user_id", recipient.ID, "error", err)
		return nil, fmt.Errorf("%w: failed to build recipient identity: %w", domain.ErrInvalidUserIdentity, err)
	}

	handshakePayload, err := mappers.DecodeHandshake(remoteChat.Handshake)
	if err != nil {
		logger.Warn("chat", "chat handshake decode failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("chat", "secret keys unmap failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	chatKey, syncKey, err := c.runtime.ChatManager.FinalizeHandshake(handshakePayload, userIdentity, secretKeys, recipientIdentity)
	if err != nil {
		logger.Warn("chat", "chat handshake finalize failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if err := c.runtime.Database.SaveChat(*remoteChat, chatKey, syncKey); err != nil {
		logger.Error("chat", "chat save failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if remoteChat.ReadState != nil {
		if err := c.runtime.Database.SaveChatReadState(remoteChat.ID, remoteChat.ReadState.LastReadMessageID, remoteChat.ReadState.LastReadAt, 0); err != nil {
			logger.Warn("chat", "read state save failed", "chat_id", chatID, "error", err)
		}
	}

	c.savePeerReadState(remoteChat.ID, remoteChat.PeerReadState)

	if remoteChat.Members != nil {
		if err := c.runtime.Database.SaveUsers(*remoteChat.Members); err != nil {
			logger.Warn("chat", "users save failed", "chat_id", chatID, "count", len(*remoteChat.Members), "error", err)
		}
	}

	logger.Success("chat", "chat loaded", "chat_id", chatID)

	return c.runtime.Database.GetChat(chatID, userID)
}

func (c *ChatClient) savePeerReadState(chatID int, state *domain.ChatReadState) {
	if state == nil || state.LastReadMessageID <= 0 || state.LastReadAt == nil {
		return
	}

	if err := c.runtime.Database.AdvanceChatPeerReadState(chatID, state.LastReadMessageID, *state.LastReadAt); err != nil {
		logger.Warn("chat", "peer read state save failed", "chat_id", chatID, "error", err)
	}
}
