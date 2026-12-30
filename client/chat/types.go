package chat

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/ephmrl-team/bloom-root/domain"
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
		SharedWallpaper:   mappers.MapChatWallpaperToProto(response.SharedWallpaper),
		LocalWallpaper:    mappers.MapChatWallpaperToProto(response.LocalWallpaper),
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
