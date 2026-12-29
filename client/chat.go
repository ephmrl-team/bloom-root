package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

type CreateChatRequest struct {
	UserID string
}

type ChatResponse struct {
	domain.RawChat
	Me                *domain.User
	Recipient         *domain.User
	LastMessage       *domain.DecryptedMessageWithReply
	LastReadMessage   *domain.DecryptedMessageWithReply
	LastReadMessageID int
	UnreadCount       int
	ChatFingerprint   string
}

func mapChatResponseToProto(response *ChatResponse) *protocol.Chat {
	if response == nil {
		return nil
	}
	chat := &protocol.Chat{
		Id:                int64(response.ID),
		Handshake:         mappers.MapHandshakeToProto(response.Handshake),
		Title:             response.Title,
		Type:              response.Type,
		CreatedAt:         mappers.MapTimeToProto(response.CreatedAt),
		Online:            response.Online,
		LastSeenAt:        mappers.MapTimePtrToProto(response.LastSeenAt),
		IsMuted:           response.IsMuted,
		IsPinned:          response.IsPinned,
		PinnedAt:          mappers.MapTimePtrToProto(response.PinnedAt),
		Me:                mappers.MapUserToProto(response.Me),
		Recipient:         mappers.MapUserToProto(response.Recipient),
		LastMessage:       mappers.MapDecryptedMessageWithReplyToProto(response.LastMessage),
		LastReadMessage:   mappers.MapDecryptedMessageWithReplyToProto(response.LastReadMessage),
		LastReadMessageId: int64(response.LastReadMessageID),
		UnreadCount:       int64(response.UnreadCount),
		ChatFingerprint:   response.ChatFingerprint,
	}
	if response.Members != nil {
		chat.Members = mappers.MapUserSliceToProto(*response.Members)
	}
	return chat
}

func mapChatResponsesToProto(chats []ChatResponse) *protocol.ChatList {
	list := &protocol.ChatList{Chats: make([]*protocol.Chat, 0, len(chats))}
	for index := range chats {
		list.Chats = append(list.Chats, mapChatResponseToProto(&chats[index]))
	}
	return list
}

func chatFingerprint(chatKey []byte) string {
	if len(chatKey) == 0 {
		return ""
	}
	sum := sha256.Sum256(chatKey)
	return hex.EncodeToString(sum[:])
}

func (c *BloomClient) CreateChat(token *CancelToken, receiverUser *CreateChatRequest) ([]byte, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("chat", "create chat failed", "error", err)
		return nil, err
	}

	if receiverUser != nil {
		logger.Info("chat", "creating chat", "user_id", receiverUser.UserID)
	}

	createdChat, err := c.createChat(token.context(), receiverUser)
	if err != nil {
		logger.Error("chat", "create chat failed", "error", err)
		return nil, err
	}

	createdChatProto, err := protocol.Marshal(mapChatResponseToProto(createdChat))
	if err != nil {
		logger.Error("chat", "create chat marshal failed", "error", err)
		return nil, err
	}

	logger.Success("chat", "chat created", "chat_id", createdChat.ID)

	return createdChatProto, nil
}

func (c *BloomClient) GetChats(token *CancelToken) ([]byte, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("chat", "get chats failed", "error", err)
		return nil, err
	}

	logger.Info("chat", "loading chats")

	chats, err := c.getChatsContext(token.context())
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

func (c *BloomClient) GetLocalChats() ([]byte, error) {
	if _, err := c.getCredentials(); err != nil {
		logger.Error("chat", "get local chats failed", "error", err)
		return nil, err
	}

	chats, err := c.getLocalChats()
	if err != nil {
		logger.Error("chat", "get local chats failed", "error", err)
		return nil, err
	}

	chatsProto, err := protocol.Marshal(mapChatResponsesToProto(chats))
	if err != nil {
		logger.Error("chat", "get local chats marshal failed", "error", err)
		return nil, err
	}

	logger.Success("chat", "local chats loaded", "count", len(chats))

	return chatsProto, nil
}

func (c *BloomClient) RegisterChatsListener(listener ChatsListener) {
	c.listenerMu.Lock()
	c.chatsListener = listener
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener registered")

	go func() {
		defer c.recoverBackground("chats-listener-refresh")

		c.notifyChatsUpdated()
	}()
}

func (c *BloomClient) UnregisterChatsListener() {
	c.listenerMu.Lock()
	c.chatsListener = nil
	c.hasLastChatsHash = false
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener unregistered")
}

func (c *BloomClient) StartChatsSync() {
	c.syncMu.Lock()
	if c.syncCancel != nil {
		c.syncMu.Unlock()
		logger.Warn("chat", "chats sync already running")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.syncCancel = cancel
	c.syncDone = done
	c.syncMu.Unlock()

	logger.Info("chat", "chats sync started")

	go func() {
		defer close(done)
		defer c.recoverBackground("chats-sync")

		c.syncRemoteChats(ctx)
		c.FreeMemory()

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.syncRemoteChats(ctx)
			}
		}
	}()
}

func (c *BloomClient) StopChatsSync() {
	c.syncMu.Lock()
	cancel := c.syncCancel
	done := c.syncDone
	c.syncCancel = nil
	c.syncDone = nil
	if cancel != nil {
		cancel()
	}
	c.syncMu.Unlock()

	if done != nil {
		logger.Info("chat", "chats sync stopping")
		<-done
		logger.Info("chat", "chats sync stopped")
		c.FreeMemory()
	}
}

func (c *BloomClient) savePeerReadState(chatID int, state *domain.ChatReadState) {
	if state == nil || state.LastReadMessageID <= 0 || state.LastReadAt == nil {
		return
	}

	if err := c.database.AdvanceChatPeerReadState(chatID, state.LastReadMessageID, *state.LastReadAt); err != nil {
		logger.Warn("chat", "peer read state save failed", "chat_id", chatID, "error", err)
	}
}

func getChatOtherMember(chat *domain.Chat, memberID string) *domain.User {
	if chat == nil || chat.Members == nil {
		return nil
	}

	for i := range *chat.Members {
		member := &(*chat.Members)[i]
		if member.ID == "" {
			continue
		}
		if member.ID != memberID {
			return member
		}
	}

	return nil
}

func pinnedAtForChat(chat domain.RawChat, localChats map[int]domain.ChatWithKeys, chatID int) *time.Time {
	if !chat.IsPinned {
		return nil
	}

	if local, exists := localChats[chatID]; exists && local.PinnedAt != nil {
		return local.PinnedAt
	}

	at := time.Now().UTC()
	return &at
}

func pinnedChatComesFirst(leftPinned bool, leftPinnedAt *time.Time, leftID int, rightPinned bool, rightPinnedAt *time.Time, rightID int) (bool, bool) {
	if leftPinned != rightPinned {
		return leftPinned, true
	}

	if !leftPinned {
		return false, false
	}

	if leftPinnedAt != nil && rightPinnedAt != nil {
		if !leftPinnedAt.Equal(*rightPinnedAt) {
			return leftPinnedAt.After(*rightPinnedAt), true
		}
		return leftID > rightID, true
	}

	if leftPinnedAt != nil {
		return true, true
	}
	if rightPinnedAt != nil {
		return false, true
	}

	return leftID > rightID, true
}

func getChatRecipient(chat *domain.Chat, memberID string) (*domain.User, error) {
	if chat == nil {
		return nil, domain.ErrInvalidChat
	}

	if memberID == "" {
		return nil, domain.ErrNotAuthenticated
	}

	if chat.Type != "" && chat.Type != "private" {
		return nil, fmt.Errorf("%w: %s", domain.ErrUnsupportedChatType, chat.Type)
	}

	if chat.Members != nil && len(*chat.Members) > 2 {
		return nil, fmt.Errorf("%w: chat has %d members", domain.ErrUnsupportedChatType, len(*chat.Members))
	}

	recipient := getChatOtherMember(chat, memberID)
	if recipient == nil {
		return nil, domain.ErrChatRecipientNotFound
	}

	return recipient, nil
}

func (c *BloomClient) getChatRecipient(chat *domain.Chat, memberID string) (*domain.User, error) {
	return c.getChatRecipientWithBlockedUsers(chat, memberID, c.getBlockedUserSet())
}

func (c *BloomClient) getChatRecipientWithBlockedUsers(chat *domain.Chat, memberID string, blockedUsers map[string]struct{}) (*domain.User, error) {
	recipient, err := getChatRecipient(chat, memberID)
	if err != nil {
		return nil, err
	}

	_, recipient.IsBlocked = blockedUsers[recipient.ID]

	return recipient, nil
}

func (c *BloomClient) createChat(ctx context.Context, receiverUser *CreateChatRequest) (*ChatResponse, error) {
	if receiverUser == nil {
		logger.Warn("chat", "chat creation failed", "reason", "receiver request is nil")
		return nil, fmt.Errorf("%w: receiver request is nil", domain.ErrInvalidUserIdentity)
	}
	if receiverUser.UserID == "" {
		logger.Warn("chat", "chat creation failed", "reason", "receiver user ID is empty")
		return nil, fmt.Errorf("%w: receiver user ID is empty", domain.ErrInvalidUserIdentity)
	}

	logger.Info("chat", "chat creation started", "user_id", receiverUser.UserID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	creds, err := c.loadCredentials()
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	sender, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("chat", "chat creation failed", "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	receiver, err := c.getOrFetchUser(ctx, receiverUser.UserID)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}
	if receiver == nil {
		logger.Warn("chat", "chat creation failed", "user_id", receiverUser.UserID, "reason", "receiver not found")
		return nil, fmt.Errorf("%w: receiver not found", domain.ErrInvalidUserIdentity)
	}
	if receiver.ID != receiverUser.UserID {
		logger.Warn("chat", "chat creation failed", "expected_user_id", receiverUser.UserID, "actual_user_id", receiver.ID)
		return nil, fmt.Errorf("%w: receiver ID mismatch", domain.ErrIdentityMismatch)
	}

	receiverIdentity, err := mappers.ConvertUserToIdentity(receiver)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}

	createdChat, chatKey, syncKey, err := c.chatManager.Create(ctx, sender, receiverIdentity, secretKeys)
	if err != nil {
		logger.Error("chat", "chat creation failed", "user_id", receiverUser.UserID, "error", err)
		return nil, err
	}
	if createdChat == nil {
		logger.Warn("chat", "chat creation failed", "reason", "empty chat response")
		return nil, domain.ErrInvalidChat
	}

	err = c.database.SaveChat(*createdChat, chatKey, syncKey)
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	recipient := receiver
	if createdChat.Members != nil {
		for i := range *createdChat.Members {
			if _, err := mappers.ConvertUserToIdentity(&(*createdChat.Members)[i]); err != nil {
				logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "member_id", (*createdChat.Members)[i].ID, "error", err)
				return nil, fmt.Errorf("failed to verify chat member %s: %w", (*createdChat.Members)[i].ID, err)
			}
		}
	}

	c.applyUserBlockState(recipient)

	me, err := decodeStoredUser(creds.UserJSON)
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	response := ChatResponse{
		RawChat:         createdChat.RawChat,
		Me:              me,
		Recipient:       recipient,
		ChatFingerprint: chatFingerprint(chatKey),
	}

	if createdChat.Members != nil && len(*createdChat.Members) > 0 {
		err = c.database.SaveUsers(*createdChat.Members)
	} else {
		err = c.database.SaveUser(recipient)
	}
	if err != nil {
		logger.Error("chat", "chat creation failed", "chat_id", createdChat.ID, "error", err)
		return nil, err
	}

	logger.Success("chat", "chat created", "chat_id", createdChat.ID, "user_id", receiverUser.UserID)

	return &response, nil
}

func (c *BloomClient) getChatsContext(ctx context.Context) (*[]ChatResponse, error) {
	if _, err := c.getCredentials(); err != nil {
		return nil, err
	}

	creds, err := c.loadCredentials()
	if err != nil {
		return nil, err
	}

	blockedUsers := c.getBlockedUserSet()

	me, err := decodeStoredUser(creds.UserJSON)
	if err != nil {
		return nil, err
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		return nil, err
	}

	chats, err := c.chatManager.GetChats(ctx)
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

	localChats, err := c.database.GetChats(creds.UserID)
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

			updatedChats = append(updatedChats, domain.ChatWithKeys{
				RawChat: rawChat,
				ChatKey: lc.ChatKey,
				SyncKey: lc.SyncKey,
			})
		}

		if chat.Type == "private" {
			c.setChatPresence(chat.ID, chat.Online, chat.LastSeenAt)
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

		if presence, ok := c.getChatPresence(chat.ID); ok {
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
					decryptedLastMessage, err := c.messageManager.DecryptMessage(chat.EncryptedLastMessage, lc.ChatKey, lc.SyncKey, userIdentity, recipientIdentity)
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
					decryptedLastReadMessage, err := c.messageManager.DecryptMessage(chat.EncryptedLastReadMessage, lc.ChatKey, lc.SyncKey, userIdentity, recipientIdentity)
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

	missing, err := c.database.GetMissingChatIDs(ids)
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

		chatKey, syncKey, err := c.chatManager.FinalizeHandshake(handshakePayload, userIdentity, secretKeys, recipientIdentity)
		if err != nil {
			logger.Warn("chat", "chat handshake finalize failed", "chat_id", id, "error", err)
			brokenChats[id] = struct{}{}
			continue
		}

		if idx, found := resultMap[id]; found {
			result[idx].ChatFingerprint = chatFingerprint(chatKey)
		}

		if chat.EncryptedLastMessage != nil {
			decLastMessage, err := c.messageManager.DecryptMessage(chat.EncryptedLastMessage, chatKey, syncKey, userIdentity, recipientIdentity)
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
			decLastReadMessage, err := c.messageManager.DecryptMessage(chat.EncryptedLastReadMessage, chatKey, syncKey, userIdentity, recipientIdentity)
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
		err = c.database.SaveChats(chatsToSave)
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
		if err := c.database.SaveUsers(members); err != nil {
			logger.Warn("chat", "users save failed", "count", len(members), "error", err)
		}
	}

	if len(messages) > 0 {
		if err := c.database.SaveMessages(messages); err != nil {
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

		if err := c.database.SaveChatReadState(result[i].ID, result[i].LastReadMessageID, lastReadAt, result[i].UnreadCount); err != nil {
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
		pending, err := c.database.HasPendingSends(localChat.ID)
		if err != nil || pending {
			continue
		}
		unsent, err := c.database.HasUnsentMessages(localChat.ID)
		if err != nil || unsent {
			continue
		}
		if err := c.database.DeleteChatForSelf(localChat.ID); err != nil {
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

	logger.Success("chat", "chats loaded", "count", len(result))

	return &result, nil
}

func (c *BloomClient) syncChatsMessageDeletions(ctx context.Context, chats []domain.Chat, localChatsMap map[int]domain.ChatWithKeys, userID string) {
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
			_ = c.syncMessageDeletions(ctx, chat.ID)
			changed = true
		}
	}

	if !changed {
		return
	}

	localChats, err := c.database.GetChats(userID)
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

func (c *BloomClient) getChatContext(ctx context.Context, chatID int, userID string) (*domain.ChatWithKeys, error) {
	chat, err := c.database.GetChat(chatID, userID)
	if err != nil {
		logger.Error("chat", "chat cache lookup failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chat != nil {
		logger.Info("chat", "chat cache hit", "chat_id", chatID)
		return chat, nil
	}

	creds, err := c.loadCredentials()
	if err != nil {
		logger.Error("chat", "credentials load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("chat", "user identity build failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	remoteChat, err := c.chatManager.GetChat(ctx, chatID)
	if err != nil {
		logger.Error("chat", "remote chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if remoteChat == nil {
		logger.Warn("chat", "remote chat not found", "chat_id", chatID)
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	recipient, err := getChatRecipient(remoteChat, creds.UserID)
	if err != nil {
		logger.Warn("chat", "chat recipient lookup failed", "chat_id", chatID, "user_id", creds.UserID, "error", err)
		return nil, err
	}

	recipientIdentity, err := mappers.ConvertUserToIdentity(recipient)
	if err != nil {
		logger.Warn("chat", "recipient identity failed", "chat_id", chatID, "user_id", recipient.ID, "error", err)
		return nil, fmt.Errorf("%w: failed to build recipient identity: %w", domain.ErrInvalidUserIdentity, err)
	}

	handshakePayload, err := mappers.DecodeHandshake(remoteChat.Handshake)
	if err != nil {
		logger.Warn("chat", "chat handshake decode failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("chat", "secret keys unmap failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	chatKey, syncKey, err := c.chatManager.FinalizeHandshake(handshakePayload, userIdentity, secretKeys, recipientIdentity)
	if err != nil {
		logger.Warn("chat", "chat handshake finalize failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if err := c.database.SaveChat(*remoteChat, chatKey, syncKey); err != nil {
		logger.Error("chat", "chat save failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if remoteChat.ReadState != nil {
		if err := c.database.SaveChatReadState(remoteChat.ID, remoteChat.ReadState.LastReadMessageID, remoteChat.ReadState.LastReadAt, 0); err != nil {
			logger.Warn("chat", "read state save failed", "chat_id", chatID, "error", err)
		}
	}

	c.savePeerReadState(remoteChat.ID, remoteChat.PeerReadState)

	if remoteChat.Members != nil {
		if err := c.database.SaveUsers(*remoteChat.Members); err != nil {
			logger.Warn("chat", "users save failed", "chat_id", chatID, "count", len(*remoteChat.Members), "error", err)
		}
	}

	logger.Success("chat", "chat loaded", "chat_id", chatID)

	return c.database.GetChat(chatID, userID)
}

func (c *BloomClient) getLocalChats() ([]ChatResponse, error) {
	creds, err := c.getCredentials()
	if err != nil {
		return nil, err
	}

	chats, err := c.database.GetChats(creds.UserID)
	if err != nil {
		return nil, err
	}

	blockedUsers := c.getBlockedUserSet()

	me, err := decodeStoredUser(creds.UserJSON)
	if err != nil {
		return nil, err
	}

	sort.SliceStable(chats, func(i, j int) bool {
		left := &chats[i]
		right := &chats[j]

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

	result := make([]ChatResponse, 0, len(chats))
	for i := range chats {
		chat := &chats[i]

		recipient, err := c.getChatRecipientWithBlockedUsers(&domain.Chat{
			RawChat: chat.RawChat,
		}, creds.UserID, blockedUsers)
		if err != nil {
			logger.Warn("chat", "local chat skipped", "chat_id", chat.ID, "user_id", creds.UserID, "error", err)
			continue
		}

		if _, err := mappers.ConvertUserToIdentity(recipient); err != nil {
			logger.Warn("chat", "local chat recipient identity failed", "chat_id", chat.ID, "user_id", recipient.ID, "error", err)
			continue
		}

		var lastMessage *domain.DecryptedMessageWithReply
		if chat.LastMessage != nil {
			mapped := mappers.MapDomainMessageToDecrypted(chat.LastMessage)
			if chat.PeerLastReadAt != nil && mapped.ID <= chat.PeerLastReadMessageID {
				mapped.SeenAt = chat.PeerLastReadAt
			}
			lastMessage = &mapped
		}

		var lastReadMessage *domain.DecryptedMessageWithReply
		if chat.LastReadMessage != nil {
			mapped := mappers.MapDomainMessageToDecrypted(chat.LastReadMessage)
			lastReadMessage = &mapped
		}

		newChatObject := ChatResponse{
			RawChat:           chat.RawChat,
			Me:                me,
			Recipient:         recipient,
			LastMessage:       lastMessage,
			LastReadMessage:   lastReadMessage,
			LastReadMessageID: chat.LastReadMessageID,
			UnreadCount:       chat.UnreadCount,
			ChatFingerprint:   chatFingerprint(chat.ChatKey),
		}

		if presence, ok := c.getChatPresence(chat.ID); ok {
			newChatObject.Online = presence.Online
			newChatObject.LastSeenAt = presence.LastSeenAt
		}

		result = append(result, newChatObject)
	}

	return result, nil
}

func (c *BloomClient) notifyChatsUpdated() {
	c.notifyChatsUpdatedLocal()
}

func (c *BloomClient) notifyChatsUpdatedLocal() {
	c.listenerMu.RLock()
	listener := c.chatsListener
	c.listenerMu.RUnlock()

	if listener == nil || c.database == nil {
		return
	}

	localChatsBytes, err := c.GetLocalChats()
	if err != nil {
		logger.Error("chat", "local chats refresh failed", "error", err)
		return
	}

	hash := sha256.Sum256(localChatsBytes)

	c.listenerMu.Lock()
	listener = c.chatsListener
	if listener == nil || (c.hasLastChatsHash && c.lastChatsHash == hash) {
		c.listenerMu.Unlock()
		return
	}
	c.lastChatsHash = hash
	c.hasLastChatsHash = true
	c.listenerMu.Unlock()

	logger.Info("chat", "chats listener notified")

	listener.OnChatsUpdated(localChatsBytes)
}

func (c *BloomClient) syncRemoteChats(ctx context.Context) {
	c.refreshBlockedUsers()

	_, err := c.getChatsContext(ctx)
	if err != nil {
		logger.Error("chat", "chats sync failed", "error", err)
		return
	}

	c.notifyChatsUpdated()
}
