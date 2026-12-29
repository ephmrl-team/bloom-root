package chat

import (
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
)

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

func (c *ChatClient) GetChatRecipient(chat *domain.Chat, memberID string) (*domain.User, error) {
	return c.getChatRecipientWithBlockedUsers(chat, memberID, c.runtime.User.BlockedUserSet())
}

func (c *ChatClient) getChatRecipientWithBlockedUsers(chat *domain.Chat, memberID string, blockedUsers map[string]struct{}) (*domain.User, error) {
	recipient, err := getChatRecipient(chat, memberID)
	if err != nil {
		return nil, err
	}

	_, recipient.IsBlocked = blockedUsers[recipient.ID]

	return recipient, nil
}

func (c *ChatClient) GetChatOtherMember(chat *domain.Chat, memberID string) *domain.User {
	return getChatOtherMember(chat, memberID)
}
