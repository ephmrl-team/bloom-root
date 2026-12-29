package client

import (
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) PinChat(token *CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "pinning chat", "chat_id", chatID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("chat", "pin chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if err := c.checkPinnedChatLimit(chatID); err != nil {
		logger.Warn("chat", "pin chat rejected", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	state, err := c.chatManager.PinChat(token.context(), chatID)
	if err != nil {
		logger.Error("chat", "pin chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.applyChatPinState(state)

	stateProto, err := protocol.Marshal(mappers.MapChatPinStateToProto(state))
	if err != nil {
		logger.Error("chat", "pin chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat pinned", "chat_id", state.ChatID)

	return stateProto, nil
}

func (c *BloomClient) UnpinChat(token *CancelToken, chatID int) ([]byte, error) {
	logger.Info("chat", "unpinning chat", "chat_id", chatID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("chat", "unpin chat failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	state, err := c.chatManager.UnpinChat(token.context(), chatID)
	if err != nil {
		logger.Error("chat", "unpin chat failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.applyChatPinState(state)

	stateProto, err := protocol.Marshal(mappers.MapChatPinStateToProto(state))
	if err != nil {
		logger.Error("chat", "unpin chat marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat unpinned", "chat_id", state.ChatID)

	return stateProto, nil
}

func (c *BloomClient) checkPinnedChatLimit(chatID int) error {
	pinned, err := c.database.IsChatPinned(chatID)
	if err != nil {
		return err
	}
	if pinned {
		return nil
	}

	count, err := c.database.CountPinnedChats()
	if err != nil {
		return err
	}
	if count >= domain.MaxPinnedChats {
		return fmt.Errorf("%w: maximum %d", domain.ErrPinnedChatLimit, domain.MaxPinnedChats)
	}

	return nil
}

func (c *BloomClient) applyChatPinState(state *domain.ChatPinState) {
	if state == nil || state.ChatID == 0 {
		return
	}

	var pinnedAt *time.Time
	if state.IsPinned {
		at := time.Now().UTC()
		pinnedAt = &at
	}

	if err := c.database.SetChatPinned(state.ChatID, state.IsPinned, pinnedAt); err != nil {
		logger.Warn("chat", "chat pin state save failed", "chat_id", state.ChatID, "is_pinned", state.IsPinned, "error", err)
		return
	}

	c.notifyChatsUpdated()
}
