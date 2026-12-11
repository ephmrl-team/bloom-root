package client

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *BloomClient) MuteChat(token *CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "muting chat", "chat_id", chatID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("chat", "mute chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	state, err := c.chatManager.MuteChat(token.context(), chatID)
	if err != nil {
		logger.Error("chat", "mute chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.applyChatMuteState(state)

	stateJSON, err := json.Marshal(state)
	if err != nil {
		logger.Error("chat", "mute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat muted", "chat_id", state.ChatID)

	return stateJSON, nil
}

func (c *BloomClient) UnmuteChat(token *CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "unmuting chat", "chat_id", chatID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("chat", "unmute chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	state, err := c.chatManager.UnmuteChat(token.context(), chatID)
	if err != nil {
		logger.Error("chat", "unmute chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.applyChatMuteState(state)

	stateJSON, err := json.Marshal(state)
	if err != nil {
		logger.Error("chat", "unmute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat unmuted", "chat_id", state.ChatID)

	return stateJSON, nil
}

func (c *BloomClient) applyChatMuteState(state *domain.ChatMuteState) {
	if state == nil || state.ChatID == 0 {
		return
	}

	if err := c.database.SetChatMuted(state.ChatID, state.IsMuted); err != nil {
		logger.Warn("chat", "chat mute state save failed", "chat_id", state.ChatID, "is_muted", state.IsMuted, "error", err)
		return
	}

	c.notifyChatsUpdated()
}
