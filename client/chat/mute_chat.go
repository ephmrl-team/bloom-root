package chat

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) MuteChat(token *core.CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "muting chat", "chat_id", chatID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("chat", "mute chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	state, err := c.runtime.ChatManager.MuteChat(token.Context(), chatID)
	if err != nil {
		logger.Error("chat", "mute chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.ApplyChatMuteState(state)

	stateProto, err := protocol.Marshal(mappers.MapChatMuteStateToProto(state))
	if err != nil {
		logger.Error("chat", "mute chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat muted", "chat_id", state.ChatID)

	return stateProto, nil
}
