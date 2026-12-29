package chat

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) CreateChat(token *core.CancelToken, receiverUser *CreateChatRequest) ([]byte, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("chat", "create chat failed", "error", err)
		return nil, err
	}

	if receiverUser != nil {
		logger.Info("chat", "creating chat", "user_id", receiverUser.UserID)
	}

	createdChat, err := c.createChat(token.Context(), receiverUser)
	if err != nil {
		logger.Error("chat", "create chat failed", "error", err)
		return nil, err
	}

	createdChatProto, err := protocol.Marshal(mapChatResponseToProto(createdChat))
	if err != nil {
		logger.Error("chat", "create chat marshal failed", "error", err)
		return nil, err
	}

	logger.Success("chat", "chat created", "chat_id", createdChat.ID)

	return createdChatProto, nil
}

func (c *ChatClient) createChat(ctx context.Context, receiverUser *CreateChatRequest) (*ChatResponse, error) {
	if receiverUser == nil {
		logger.Warn("chat", "chat creation failed", "reason", "receiver request is nil")
		return nil, fmt.Errorf("%w: receiver request is nil", domain.ErrInvalidUserIdentity)
	}
	if receiverUser.UserID == "" {
		logger.Warn("chat", "chat creation failed", "reason", "receiver user ID is empty")
		return nil, fmt.Errorf("%w: receiver user ID is empty", domain.ErrInvalidUserIdentity)
	}

	logger.Info("chat", "chat creation started", "user_id", receiverUser.UserID)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	creds, err := c.runtime.Session.LoadCredentials()
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	sender, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	receiver, err := c.runtime.User.GetOrFetchUserModel(ctx, receiverUser.UserID)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}
	if receiver == nil {
		logger.Warn("chat", "chat creation failed", "user_id", receiverUser.UserID, "reason", "receiver not found")
		return nil, fmt.Errorf("%w: receiver not found", domain.ErrInvalidUserIdentity)
	}
	if receiver.ID != receiverUser.UserID {
		logger.Warn("chat", "chat creation failed", "expected_user_id", receiverUser.UserID, "actual_user_id", receiver.ID)
		return nil, fmt.Errorf("%w: receiver ID mismatch", domain.ErrIdentityMismatch)
	}

	receiverIdentity, err := mappers.ConvertUserToIdentity(receiver)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}

	createdChat, chatKey, syncKey, err := c.runtime.ChatManager.Create(ctx, sender, receiverIdentity, secretKeys)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}
	if createdChat == nil {
		logger.Warn("chat", "chat creation failed", "reason", "empty chat response")
		return nil, domain.ErrInvalidChat
	}

	err = c.runtime.Database.SaveChat(*createdChat, chatKey, syncKey)
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	recipient := receiver
	if createdChat.Members != nil {
		for i := range *createdChat.Members {
			if _, err := mappers.ConvertUserToIdentity(&(*createdChat.Members)[i]); err != nil {
				logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "member_id", (*createdChat.Members)[i].ID, "error", err)
				return nil, fmt.Errorf("failed to verify chat member %s: %w", (*createdChat.Members)[i].ID, err)
			}
		}
	}

	c.runtime.User.ApplyUserBlockState(recipient)

	me, err := c.runtime.Session.DecodeStoredUser(creds.UserJSON)
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	response := ChatResponse{
		RawChat:         createdChat.RawChat,
		Me:              me,
		Recipient:       recipient,
		ChatFingerprint: chatFingerprint(chatKey),
	}

	if createdChat.Members != nil && len(*createdChat.Members) > 0 {
		err = c.runtime.Database.SaveUsers(*createdChat.Members)
	} else {
		err = c.runtime.Database.SaveUser(recipient)
	}
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat created", "chat_id", createdChat.ID, "user_id", receiverUser.UserID)

	return &response, nil
}
