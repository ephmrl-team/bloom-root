package chat

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) UnmuteChat(token *core.CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "unmuting chat", "chat_id", chatID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("chat", "unmute chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	state, err := c.runtime.ChatManager.UnmuteChat(token.Context(), chatID)
	if err != nil {
		logger.Error("chat", "unmute chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.ApplyChatMuteState(state)

	stateProto, err := protocol.Marshal(mappers.MapChatMuteStateToProto(state))
	if err != nil {
		logger.Error("chat", "unmute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat unmuted", "chat_id", state.ChatID)

	return stateProto, nil
}
