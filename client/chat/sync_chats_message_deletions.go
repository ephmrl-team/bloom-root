package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) syncChatsMessageDeletions(ctx context.Context, chats []domain.Chat, localChatsMap map[int]domain.ChatWithKeys, userID string) {
	changed := false

	for i := range chats {
		chat := &chats[i]
		lc, exists := localChatsMap[chat.ID]
		if !exists {
			continue
		}

		localLastID := 0
		if lc.LastMessage != nil {
			localLastID = lc.LastMessage.ID
		}
		remoteLastID := 0
		if chat.EncryptedLastMessage != nil {
			remoteLastID = chat.EncryptedLastMessage.ID
		}
		localReadID := 0
		if lc.LastReadMessage != nil {
			localReadID = lc.LastReadMessage.ID
		}
		remoteReadID := 0
		if chat.EncryptedLastReadMessage != nil {
			remoteReadID = chat.EncryptedLastReadMessage.ID
		}

		if localLastID > remoteLastID || localReadID > remoteReadID {
			_ = c.runtime.Message.SyncMessageDeletionsContext(ctx, chat.ID)
			changed = true
		}
	}

	if !changed {
		return
	}

	localChats, err := c.runtime.Database.GetChats(userID)
	if err != nil {
		logger.Warn("chat", "local chats reload failed", "error", err)
		return
	}

	for id := range localChatsMap {
		delete(localChatsMap, id)
	}
	for _, lc := range localChats {
		localChatsMap[lc.ID] = lc
	}
}
