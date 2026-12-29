package message

import (
	"context"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) applyMessageDeletion(deletion *domain.MessageDeletion) (*domain.MessageDeletedEvent, bool, error) {
	if deletion == nil || deletion.ChatID == 0 || deletion.MessageID == 0 {
		return nil, false, nil
	}

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		return nil, false, err
	}

	removed, err := c.runtime.Database.DeleteMessage(deletion.ChatID, deletion.MessageID, creds.UserID)
	if err != nil {
		return nil, false, err
	}
	if !removed {
		return nil, false, nil
	}

	return &domain.MessageDeletedEvent{
		Type:        "message.deleted",
		ID:          deletion.ID,
		ChatID:      deletion.ChatID,
		MessageIDs:  []int{deletion.MessageID},
		ForEveryone: deletion.ForEveryone,
		DeletedAt:   deletion.DeletedAt,
	}, true, nil
}

func (c *MessageClient) notifyMessageDeleted(event *domain.MessageDeletedEvent) {
	if event == nil {
		return
	}

	eventProto, err := protocol.Marshal(mappers.MapMessageDeletedEventToProto(event))
	if err != nil {
		logger.Error("message", "message deleted marshal failed", "chat_id", event.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	listener := c.messagesDeletedListener
	c.listenerMu.RUnlock()

	if listener != nil {
		listener.OnMessagesDeleted(eventProto)
	}
}

func (c *MessageClient) applyMessageDeletedEvent(event *domain.MessageDeletedEvent) {
	if event == nil || event.ChatID == 0 || len(event.MessageIDs) == 0 {
		logger.Warn("message", "message deleted event ignored", "reason", "invalid event")
		return
	}

	removedAny := false
	for _, messageID := range event.MessageIDs {
		_, removed, err := c.applyMessageDeletion(&domain.MessageDeletion{
			ID:          event.ID,
			ChatID:      event.ChatID,
			MessageID:   messageID,
			ForEveryone: event.ForEveryone,
			DeletedAt:   event.DeletedAt,
		})
		if err != nil {
			logger.Warn("message", "message delete local apply failed", "chat_id", event.ChatID, "message_id", messageID, "error", err)
			continue
		}
		if removed {
			removedAny = true
		}
	}

	if !removedAny {
		logger.Info("message", "message already deleted", "chat_id", event.ChatID, "message_ids", event.MessageIDs)
		return
	}

	c.notifyMessageDeleted(event)
	c.runtime.Chat.NotifyChatsUpdated()

	logger.Success("message", "message deleted applied", "chat_id", event.ChatID, "message_ids", event.MessageIDs, "for_everyone", event.ForEveryone)
}

// SyncMessageDeletions incrementally applies message deletions for a chat, page by page,
// starting after the last deletion id stored locally. It is safe to call after local
// messages have been read so the cache is never blocked on the network.

func (c *MessageClient) SyncMessageDeletions(token *core.CancelToken, chatID int) error {
	return c.syncMessageDeletions(token.Context(), chatID)
}

func (c *MessageClient) syncMessageDeletions(ctx context.Context, chatID int) error {
	if c.runtime.Database == nil || chatID <= 0 {
		return nil
	}

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Warn("message", "message deletions sync credentials load failed", "chat_id", chatID, "error", err)
		return err
	}

	chat, err := c.runtime.Database.GetChat(chatID, creds.UserID)
	if err != nil {
		logger.Warn("message", "message deletions sync chat load failed", "chat_id", chatID, "error", err)
		return err
	}
	if chat == nil {
		return nil
	}

	cursor, err := c.runtime.Database.GetChatLastDeletionID(chatID)
	if err != nil {
		logger.Warn("message", "message deletions sync state load failed", "chat_id", chatID, "error", err)
		return err
	}

	removedAny := false
	for {
		page, err := c.runtime.MessageManager.GetDeletions(ctx, chatID, cursor, 100)
		if err != nil {
			logger.Warn("message", "message deletions sync failed", "chat_id", chatID, "after_id", cursor, "error", err)
			if removedAny {
				c.runtime.Chat.NotifyChatsUpdated()
			}
			return err
		}
		if page == nil || len(page.Deletions) == 0 {
			break
		}

		nextCursor := page.LastID
		for _, deletion := range page.Deletions {
			if deletion == nil {
				continue
			}
			if deletion.ID > nextCursor {
				nextCursor = deletion.ID
			}

			event, removed, err := c.applyMessageDeletion(deletion)
			if err != nil {
				logger.Warn("message", "message deletions sync apply failed", "chat_id", chatID, "message_id", deletion.MessageID, "error", err)
				continue
			}
			if removed {
				removedAny = true
				c.notifyMessageDeleted(event)
			}
		}

		if nextCursor <= cursor {
			break
		}

		cursor = nextCursor
		if err := c.runtime.Database.SetChatLastDeletionID(chatID, cursor); err != nil {
			logger.Warn("message", "message deletions sync state save failed", "chat_id", chatID, "last_deletion_id", cursor, "error", err)
			if removedAny {
				c.runtime.Chat.NotifyChatsUpdated()
			}
			return err
		}

		if len(page.Deletions) < 100 {
			break
		}
	}

	if removedAny {
		c.runtime.Chat.NotifyChatsUpdated()
		logger.Success("message", "message deletions synced", "chat_id", chatID, "last_deletion_id", cursor)
	}

	return nil
}

func (c *MessageClient) DeleteMessage(token *core.CancelToken, messageID int, scope string) ([]byte, error) {
	logger.Info("message", "deleting message", "message_id", messageID, "scope", scope)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("message", "message delete failed", "message_id", messageID, "error", err)
		return nil, err
	}

	event, err := c.runtime.MessageManager.DeleteMessage(token.Context(), messageID, scope)
	if err != nil {
		logger.Error("message", "message delete failed", "message_id", messageID, "scope", scope, "error", err)
		return nil, err
	}

	c.applyMessageDeletedEvent(event)

	eventProto, err := protocol.Marshal(mappers.MapMessageDeletedEventToProto(event))
	if err != nil {
		logger.Error("message", "message delete marshal failed", "message_id", messageID, "error", err)
		return nil, err
	}

	logger.Success("message", "message deleted", "message_id", messageID, "chat_id", event.ChatID, "scope", scope, "for_everyone", event.ForEveryone)

	return eventProto, nil
}

func (c *MessageClient) ApplyMessageDeletedEvent(event *domain.MessageDeletedEvent) {
	c.applyMessageDeletedEvent(event)
}

func (c *MessageClient) SyncMessageDeletionsContext(ctx context.Context, chatID int) error {
	return c.syncMessageDeletions(ctx, chatID)
}
