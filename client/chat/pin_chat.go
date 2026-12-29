package chat

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) PinChat(token *core.CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "pinning chat", "chat_id", chatID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("chat", "pin chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if err := c.checkPinnedChatLimit(chatID); err != nil {
		logger.Warn("chat", "pin chat rejected", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	state, err := c.runtime.ChatManager.PinChat(token.Context(), chatID)
	if err != nil {
		logger.Error("chat", "pin chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.ApplyChatPinState(state)

	stateProto, err := protocol.Marshal(mappers.MapChatPinStateToProto(state))
	if err != nil {
		logger.Error("chat", "pin chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat pinned", "chat_id", state.ChatID)

	return stateProto, nil
}

func (c *ChatClient) checkPinnedChatLimit(chatID int) error {
	pinned, err := c.runtime.Database.IsChatPinned(chatID)
	if err != nil {
		return err
	}
	if pinned {
		return nil
	}

	count, err := c.runtime.Database.CountPinnedChats()
	if err != nil {
		return err
	}
	if count >= domain.MaxPinnedChats {
		return fmt.Errorf("%w: maximum %d", domain.ErrPinnedChatLimit, domain.MaxPinnedChats)
	}

	return nil
}
