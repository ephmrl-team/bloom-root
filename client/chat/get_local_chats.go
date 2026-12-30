package chat

import (
	"sort"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ChatClient) GetLocalChats() ([]byte, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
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

func (c *ChatClient) getLocalChats() ([]ChatResponse, error) {
	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	chats, err := c.runtime.Database.GetChats(creds.UserID)
	if err != nil {
		return nil, err
	}

	blockedUsers := c.runtime.User.BlockedUserSet()

	me, err := c.runtime.Session.DecodeStoredUser(creds.UserJSON)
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
	chatKeys := make(map[int][]byte, len(chats))
	for i := range chats {
		chat := &chats[i]
		chatKeys[chat.ID] = chat.ChatKey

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

		if presence, ok := c.runtime.Presence.GetChatPresence(chat.ID); ok {
			newChatObject.Online = presence.Online
			newChatObject.LastSeenAt = presence.LastSeenAt
		}

		result = append(result, newChatObject)
	}
	c.decryptWallpapers(result, chatKeys, creds.MasterKey, creds.UserID)

	return result, nil
}
