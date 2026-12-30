package chat

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) GetChats(token *core.CancelToken) ([]byte, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("chat", "get chats failed", "error", err)
		return nil, err
	}

	logger.Info("chat", "loading chats")

	chats, err := c.getChatsContext(token.Context())
	if err != nil {
		logger.Error("chat", "get chats failed", "error", err)
		return nil, err
	}

	chatsProto, err := protocol.Marshal(mapChatResponsesToProto(*chats))
	if err != nil {
		logger.Error("chat", "get chats marshal failed", "error", err)
		return nil, err
	}

	logger.Success("chat", "chats loaded", "count", len(*chats))

	return chatsProto, nil
}

func (c *ChatClient) getChatsContext(ctx context.Context) (*[]ChatResponse, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		return nil, err
	}

	creds, err := c.runtime.Session.LoadCredentials()
	if err != nil {
		return nil, err
	}

	blockedUsers := c.runtime.User.BlockedUserSet()

	me, err := c.runtime.Session.DecodeStoredUser(creds.UserJSON)
	if err != nil {
		return nil, err
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		return nil, err
	}

	if wallpaper, err := c.runtime.UserManager.GetWallpaper(ctx); err != nil {
		logger.Warn("chat", "global wallpaper load failed", "error", err)
	} else {
		payload := ""
		if wallpaper != nil && !wallpaper.Cleared {
			payload = wallpaper.Payload
		}
		if err := c.runtime.Database.SetGlobalWallpaper(payload); err != nil {
			logger.Warn("chat", "global wallpaper save failed", "error", err)
		}
	}

	chats, err := c.runtime.ChatManager.GetChats(ctx)
	if err != nil {
		var apiErr *api.ApiError
		if errors.As(err, &apiErr) && apiErr.Code == "not_found" {
			empty := []domain.Chat{}
			chats = &empty
		} else {
			logger.Error("chat", "remote chats load failed", "error", err)
			return nil, err
		}
	}
	if chats == nil {
		empty := []domain.Chat{}
		chats = &empty
	}

	logger.Info("chat", "remote chats loaded", "count", len(*chats))

	localChats, err := c.runtime.Database.GetChats(creds.UserID)
	if err != nil {
		logger.Error("chat", "local chats load failed", "error", err)
		return nil, err
	}
	localChatsMap := make(map[int]domain.ChatWithKeys, len(localChats))
	for _, lc := range localChats {
		localChatsMap[lc.ID] = lc
	}

	chatsSlice := *chats
	for i := range chatsSlice {
		chatsSlice[i].RawChat.PinnedAt = pinnedAtForChat(chatsSlice[i].RawChat, localChatsMap, chatsSlice[i].ID)
		c.savePeerReadState(chatsSlice[i].ID, chatsSlice[i].PeerReadState)
	}

	c.syncChatsMessageDeletions(ctx, chatsSlice, localChatsMap, creds.UserID)

	var result []ChatResponse
	var ids []int
	var members []domain.User
	var messages []domain.Message
	var updatedChats []domain.ChatWithKeys

	chatsMap := make(map[int]*domain.Chat, len(chatsSlice))
	resultMap := make(map[int]int)
	chatKeys := make(map[int][]byte)

	for i := range chatsSlice {
		chat := &chatsSlice[i]
		chatsMap[chat.ID] = chat

		if lc, exists := localChatsMap[chat.ID]; exists {
			rawChat := chat.RawChat
			if rawChat.Members == nil {
				rawChat.Members = lc.Members
			}
			if rawChat.Handshake == nil {
				rawChat.Handshake = lc.Handshake
			}
			chat.RawChat = rawChat
			chatKeys[chat.ID] = lc.ChatKey

			updatedChats = append(updatedChats, domain.ChatWithKeys{
				RawChat: rawChat,
				ChatKey: lc.ChatKey,
				SyncKey: lc.SyncKey,
			})
		}

		if chat.Type == "private" {
			c.runtime.Presence.SetChatPresence(chat.ID, chat.Online, chat.LastSeenAt)
		}

		recipient, err := c.getChatRecipientWithBlockedUsers(chat, creds.UserID, blockedUsers)
		if err != nil {
			logger.Warn("chat", "chat skipped", "chat_id", chat.ID, "error", err)
			continue
		}

		recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
		if err != nil {
			logger.Warn("chat", "chat skipped", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			continue
		}

		members = append(members, *recipient)
		ids = append(ids, chat.ID)

		newChatObject := ChatResponse{
			RawChat:   chat.RawChat,
			Me:        me,
			Recipient: recipient,
		}

		if presence, ok := c.runtime.Presence.GetChatPresence(chat.ID); ok {
			newChatObject.Online = presence.Online
			newChatObject.LastSeenAt = presence.LastSeenAt
		}

		if lc, exists := localChatsMap[chat.ID]; exists {
			newChatObject.ChatFingerprint = chatFingerprint(lc.ChatKey)
			if chat.EncryptedLastMessage != nil {
				if lc.LastMessage != nil && lc.LastMessage.ID == chat.EncryptedLastMessage.ID {
					mapped := mappers.MapDomainMessageToDecrypted(lc.LastMessage)
					newChatObject.LastMessage = &mapped
				} else {
					decryptedLastMessage, err := c.runtime.MessageManager.DecryptMessage(chat.EncryptedLastMessage, lc.ChatKey, lc.SyncKey, userIdentity, recipientIdentity)
					if err == nil {
						msg := domain.Message{
							MessageWithDecryptedData: domain.MessageWithDecryptedData{
								RawMessageWithReply: *chat.EncryptedLastMessage,
								Message:             *decryptedLastMessage,
							},
						}
						messages = append(messages, msg)
						mapped := mappers.MapDomainMessageToDecrypted(&msg)
						newChatObject.LastMessage = &mapped
					} else if lc.LastMessage != nil {
						logger.Warn("chat", "last message decrypt failed", "chat_id", chat.ID, "message_id", chat.EncryptedLastMessage.ID, "error", err)
						mapped := mappers.MapDomainMessageToDecrypted(lc.LastMessage)
						newChatObject.LastMessage = &mapped
					} else {
						logger.Warn("chat", "last message decrypt failed", "chat_id", chat.ID, "message_id", chat.EncryptedLastMessage.ID, "error", err)
					}
				}
			} else if lc.LastMessage != nil {
				mapped := mappers.MapDomainMessageToDecrypted(lc.LastMessage)
				newChatObject.LastMessage = &mapped
			}

			if chat.EncryptedLastReadMessage != nil {
				if lc.LastReadMessage != nil && lc.LastReadMessage.ID == chat.EncryptedLastReadMessage.ID {
					mapped := mappers.MapDomainMessageToDecrypted(lc.LastReadMessage)
					newChatObject.LastReadMessage = &mapped
				} else {
					decryptedLastReadMessage, err := c.runtime.MessageManager.DecryptMessage(chat.EncryptedLastReadMessage, lc.ChatKey, lc.SyncKey, userIdentity, recipientIdentity)
					if err == nil {
						msg := domain.Message{
							MessageWithDecryptedData: domain.MessageWithDecryptedData{
								RawMessageWithReply: *chat.EncryptedLastReadMessage,
								Message:             *decryptedLastReadMessage,
							},
						}
						messages = append(messages, msg)
						mapped := mappers.MapDomainMessageToDecrypted(&msg)
						newChatObject.LastReadMessage = &mapped
					} else if lc.LastReadMessage != nil {
						logger.Warn("chat", "last read message decrypt failed", "chat_id", chat.ID, "message_id", chat.EncryptedLastReadMessage.ID, "error", err)
						mapped := mappers.MapDomainMessageToDecrypted(lc.LastReadMessage)
						newChatObject.LastReadMessage = &mapped
					} else {
						logger.Warn("chat", "last read message decrypt failed", "chat_id", chat.ID, "message_id", chat.EncryptedLastReadMessage.ID, "error", err)
					}
				}
			} else if lc.LastReadMessage != nil {
				mapped := mappers.MapDomainMessageToDecrypted(lc.LastReadMessage)
				newChatObject.LastReadMessage = &mapped
			}
		}

		newChatObject.UnreadCount = chat.UnreadCount
		if chat.EncryptedLastReadMessage != nil {
			newChatObject.LastReadMessageID = chat.EncryptedLastReadMessage.ID
		}

		if newChatObject.LastReadMessage != nil && newChatObject.LastReadMessage.AuthorID == creds.UserID {
			if lc, exists := localChatsMap[chat.ID]; exists && lc.LastReadMessage != nil {
				mapped := mappers.MapDomainMessageToDecrypted(lc.LastReadMessage)
				newChatObject.LastReadMessage = &mapped
			} else {
				newChatObject.LastReadMessage = nil
			}
		}

		if newChatObject.LastReadMessageID == 0 {
			newChatObject.LastReadMessage = nil
		}

		result = append(result, newChatObject)
		resultMap[chat.ID] = len(result) - 1
	}

	missing, err := c.runtime.Database.GetMissingChatIDs(ids)
	if err != nil {
		logger.Error("chat", "missing chats lookup failed", "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("chat", "secret keys unmap failed", "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	var missingChats []domain.ChatWithKeys
	brokenChats := make(map[int]struct{})
	for _, id := range missing {
		chat, exists := chatsMap[id]
		if !exists {
			logger.Warn("chat", "missing chat not found in response", "chat_id", id)
			continue
		}

		chat.RawChat.PinnedAt = pinnedAtForChat(chat.RawChat, localChatsMap, id)

		recipient, err := c.getChatRecipientWithBlockedUsers(chat, creds.UserID, blockedUsers)
		if err != nil {
			logger.Warn("chat", "chat skipped", "chat_id", id, "user_id", creds.UserID, "error", err)
			continue
		}

		recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
		if err != nil {
			logger.Warn("chat", "recipient identity failed", "chat_id", id, "user_id", recipient.ID, "error", err)
			continue
		}

		handshakePayload, err := mappers.DecodeHandshake(chat.Handshake)
		if err != nil {
			logger.Warn("chat", "chat handshake decode failed", "chat_id", id, "error", err)
			brokenChats[id] = struct{}{}
			continue
		}

		chatKey, syncKey, err := c.runtime.ChatManager.FinalizeHandshake(handshakePayload, userIdentity, secretKeys, recipientIdentity)
		if err != nil {
			logger.Warn("chat", "chat handshake finalize failed", "chat_id", id, "error", err)
			brokenChats[id] = struct{}{}
			continue
		}
		chatKeys[id] = chatKey

		if idx, found := resultMap[id]; found {
			result[idx].ChatFingerprint = chatFingerprint(chatKey)
		}

		if chat.EncryptedLastMessage != nil {
			decLastMessage, err := c.runtime.MessageManager.DecryptMessage(chat.EncryptedLastMessage, chatKey, syncKey, userIdentity, recipientIdentity)
			if err == nil {
				msg := domain.Message{
					MessageWithDecryptedData: domain.MessageWithDecryptedData{
						RawMessageWithReply: *chat.EncryptedLastMessage,
						Message:             *decLastMessage,
					},
				}
				messages = append(messages, msg)

				if idx, found := resultMap[id]; found {
					mapped := mappers.MapDomainMessageToDecrypted(&msg)
					result[idx].LastMessage = &mapped
				}
			} else {
				logger.Warn("chat", "last message decrypt failed", "chat_id", id, "message_id", chat.EncryptedLastMessage.ID, "error", err)
			}
		}

		if chat.EncryptedLastReadMessage != nil {
			decLastReadMessage, err := c.runtime.MessageManager.DecryptMessage(chat.EncryptedLastReadMessage, chatKey, syncKey, userIdentity, recipientIdentity)
			if err == nil {
				msg := domain.Message{
					MessageWithDecryptedData: domain.MessageWithDecryptedData{
						RawMessageWithReply: *chat.EncryptedLastReadMessage,
						Message:             *decLastReadMessage,
					},
				}
				messages = append(messages, msg)

				if idx, found := resultMap[id]; found {
					mapped := mappers.MapDomainMessageToDecrypted(&msg)
					result[idx].LastReadMessage = &mapped
				}
			} else {
				logger.Warn("chat", "last read message decrypt failed", "chat_id", id, "message_id", chat.EncryptedLastReadMessage.ID, "error", err)
			}
		}

		newChat := domain.ChatWithKeys{
			RawChat: chat.RawChat,
			ChatKey: chatKey,
			SyncKey: syncKey,
		}

		missingChats = append(missingChats, newChat)
	}

	chatsToSave := make([]domain.ChatWithKeys, 0, len(missingChats)+len(updatedChats))
	chatsToSave = append(chatsToSave, missingChats...)
	chatsToSave = append(chatsToSave, updatedChats...)

	if len(chatsToSave) > 0 {
		err = c.runtime.Database.SaveChats(chatsToSave)
		if err != nil {
			logger.Error("chat", "chats save failed", "count", len(chatsToSave), "error", err)
			return nil, err
		}
		logger.Success("chat", "chats saved", "count", len(chatsToSave))
	}

	if len(brokenChats) > 0 {
		filtered := result[:0]
		for _, chat := range result {
			if _, broken := brokenChats[chat.ID]; broken {
				continue
			}
			filtered = append(filtered, chat)
		}
		result = filtered
		logger.Warn("chat", "broken chats skipped", "count", len(brokenChats))
	}

	for i := range result {
		chat, ok := chatsMap[result[i].ID]
		if !ok || chat.PeerReadState == nil || result[i].LastMessage == nil {
			continue
		}
		if result[i].LastMessage.ID <= chat.PeerReadState.LastReadMessageID {
			result[i].LastMessage.SeenAt = chat.PeerReadState.LastReadAt
		}
	}

	if len(members) > 0 {
		if err := c.runtime.Database.SaveUsers(members); err != nil {
			logger.Warn("chat", "users save failed", "count", len(members), "error", err)
		}
	}

	if len(messages) > 0 {
		if err := c.runtime.Database.SaveMessages(messages); err != nil {
			logger.Warn("chat", "messages save failed", "count", len(messages), "error", err)
		}
	}

	for i := range result {
		var lastReadAt *time.Time
		if lc, exists := localChatsMap[result[i].ID]; exists {
			lastReadAt = lc.LastReadAt
		}

		if result[i].LastReadMessageID == 0 {
			lastReadAt = nil
		}

		if err := c.runtime.Database.SaveChatReadState(result[i].ID, result[i].LastReadMessageID, lastReadAt, result[i].UnreadCount); err != nil {
			logger.Warn("chat", "read state save failed", "chat_id", result[i].ID, "error", err)
		}
	}

	for _, localChat := range localChats {
		if localChat.RawChat.Type != "private" {
			continue
		}
		if _, exists := chatsMap[localChat.ID]; exists {
			continue
		}
		if localChat.RawChat.CreatedAt.After(time.Now().Add(-time.Minute)) {
			continue
		}
		pending, err := c.runtime.Database.HasPendingSends(localChat.ID)
		if err != nil || pending {
			continue
		}
		unsent, err := c.runtime.Database.HasUnsentMessages(localChat.ID)
		if err != nil || unsent {
			continue
		}
		if err := c.runtime.Database.DeleteChatForSelf(localChat.ID); err != nil {
			logger.Warn("chat", "ghost chat delete failed", "chat_id", localChat.ID, "error", err)
			continue
		}
		logger.Info("chat", "ghost chat deleted", "chat_id", localChat.ID)
	}

	sort.SliceStable(result, func(i, j int) bool {
		left := &result[i]
		right := &result[j]

		if before, handled := pinnedChatComesFirst(left.IsPinned, left.PinnedAt, left.ID, right.IsPinned, right.PinnedAt, right.ID); handled {
			return before
		}

		leftLastMessage := left.LastMessage
		rightLastMessage := right.LastMessage

		if leftLastMessage != nil && rightLastMessage != nil {
			if !leftLastMessage.CreatedAt.Equal(rightLastMessage.CreatedAt) {
				return leftLastMessage.CreatedAt.After(rightLastMessage.CreatedAt)
			}

			return left.ID > right.ID
		}

		if leftLastMessage != nil {
			return true
		}
		if rightLastMessage != nil {
			return false
		}

		return left.ID > right.ID
	})

	c.decryptWallpapers(result, chatKeys, creds.MasterKey, creds.UserID)

	logger.Success("chat", "chats loaded", "count", len(result))

	return &result, nil
}
