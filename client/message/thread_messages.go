package message

import (
	"context"
	"sort"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	messageManager "github.com/ephmrl-team/bloom-root/managers/message"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *MessageClient) LoadThreadMessages(token *core.CancelToken, chatID, messageID, beforeID, afterID, count int) ([]byte, error) {
	ctx := token.Context()
	if count <= 0 {
		count = 20
	}

	chat, userIdentity, recipientIdentity, err := c.getChatMessageContext(ctx, chatID)
	if err != nil {
		logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	rootID, err := c.runtime.Database.GetMessageThreadRootID(messageID)
	if err != nil {
		logger.Error("message", "thread root load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	if rootID <= 0 {
		page, err := c.loadThreadMessagesFromServer(ctx, chatID, messageID, 0, 0, count, chat, userIdentity, recipientIdentity)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
		if len(page.Messages) == 0 {
			return protocol.Marshal(mappers.MapDecryptedMessagesToProto(nil))
		}
		rootID = page.Messages[0].ID
		c.updateThreadReached(rootID, 0, 0, page.HasBefore, page.HasAfter)
	}

	messages, err := c.runtime.Database.GetThreadMessages(rootID, beforeID, afterID, count)
	if err != nil {
		logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	topReached, bottomReached := c.getThreadReached(rootID)
	needFetch := len(messages) < count
	if beforeID > 0 {
		needFetch = needFetch && !topReached
	} else if afterID > 0 {
		needFetch = needFetch && !bottomReached
	} else {
		needFetch = needFetch && (!topReached || !bottomReached)
	}

	if len(messages) == 0 && beforeID <= 0 && afterID <= 0 {
		needFetch = true
	}

	if needFetch {
		page, err := c.loadThreadMessagesFromServer(ctx, chatID, messageID, beforeID, afterID, count, chat, userIdentity, recipientIdentity)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
		c.updateThreadReached(rootID, beforeID, afterID, page.HasBefore, page.HasAfter)

		messages, err = c.runtime.Database.GetThreadMessages(rootID, beforeID, afterID, count)
		if err != nil {
			logger.Error("message", "thread messages load failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return nil, err
		}
	}

	if beforeID <= 0 && afterID <= 0 {
		hasRoot := false
		for i := range messages {
			if messages[i].ID == rootID {
				hasRoot = true
				break
			}
		}

		if !hasRoot {
			root, err := c.runtime.Database.GetMessage(rootID)
			if err != nil {
				logger.Error("message", "thread root load failed", "chat_id", chatID, "message_id", rootID, "error", err)
				return nil, err
			}
			if root != nil {
				messages = append(messages, *root)
			}
		}
	}

	sort.SliceStable(messages, func(i, j int) bool {
		return messages[i].ID < messages[j].ID
	})

	c.runtime.Media.StoreMediaKeysFromMessages(messages)

	decrypted := mappers.MapDomainMessagesToDecrypted(messages)
	c.applyPeerSeen(chatID, decrypted)

	threadProto, err := protocol.Marshal(mappers.MapDecryptedMessagesToProto(decrypted))
	if err != nil {
		logger.Error("message", "thread messages marshal failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return nil, err
	}

	logger.Success("message", "thread messages loaded", "chat_id", chatID, "message_id", messageID, "count", len(decrypted))

	return threadProto, nil
}

func (c *MessageClient) getThreadReached(rootID int) (bool, bool) {
	c.threadReachedMu.Lock()
	defer c.threadReachedMu.Unlock()

	state := c.threadReached[rootID]
	return state.top, state.bottom
}

func (c *MessageClient) updateThreadReached(rootID, beforeID, afterID int, hasBefore, hasAfter bool) {
	c.threadReachedMu.Lock()
	defer c.threadReachedMu.Unlock()

	if c.threadReached == nil {
		c.threadReached = make(map[int]threadReachedState)
	}

	state := c.threadReached[rootID]
	switch {
	case beforeID > 0:
		state.top = !hasBefore
	case afterID > 0:
		state.bottom = !hasAfter
	default:
		state.top = !hasBefore
		state.bottom = !hasAfter
	}
	c.threadReached[rootID] = state
}

func (c *MessageClient) loadThreadMessagesFromServer(
	ctx context.Context,
	chatID int,
	messageID int,
	beforeID int,
	afterID int,
	count int,
	chat *domain.ChatWithKeys,
	userIdentity *identity.User,
	recipientIdentity *identity.User,
) (*messageManager.ThreadPage, error) {
	page, err := c.runtime.MessageManager.GetThreadMessages(
		ctx,
		chatID,
		messageID,
		beforeID,
		afterID,
		count,
		chat.ChatKey,
		chat.SyncKey,
		userIdentity,
		recipientIdentity,
	)
	if err != nil {
		return nil, err
	}

	if len(page.Messages) == 0 {
		return page, nil
	}

	if err := c.runtime.Database.SaveMessages(page.Messages); err != nil {
		return nil, err
	}

	return page, nil
}

func (c *MessageClient) ResetThreadReached() {
	c.threadReachedMu.Lock()
	c.threadReached = make(map[int]threadReachedState)
	c.threadReachedMu.Unlock()
}
