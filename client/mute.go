package client

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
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

	stateProto, err := protocol.Marshal(mappers.MapChatMuteStateToProto(state))
	if err != nil {
		logger.Error("chat", "mute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat muted", "chat_id", state.ChatID)

	return stateProto, nil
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

	stateProto, err := protocol.Marshal(mappers.MapChatMuteStateToProto(state))
	if err != nil {
		logger.Error("chat", "unmute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat unmuted", "chat_id", state.ChatID)

	return stateProto, nil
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
