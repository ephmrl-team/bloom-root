package mappers

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func MapHandshakeToProto(handshake *domain.Handshake) *protocol.Handshake {
	if handshake == nil {
		return nil
	}
	return &protocol.Handshake{
		Version:             handshake.Version,
		ReceiverCiphertext:  handshake.ReceiverCipherText,
		SenderEphemeralX448: handshake.SenderEphemeralX448,
		SenderSignature:     handshake.SenderSignature,
		EncryptedSyncKey: &protocol.EncryptedSyncKey{
			Ciphertext: handshake.EncryptedSyncKey.CipherText,
			Nonce:      handshake.EncryptedSyncKey.Nonce,
		},
	}
}

func MapChatMuteStateToProto(state *domain.ChatMuteState) *protocol.ChatMuteState {
	if state == nil {
		return nil
	}
	return &protocol.ChatMuteState{
		ChatId:  int64(state.ChatID),
		IsMuted: state.IsMuted,
	}
}

func MapChatPinStateToProto(state *domain.ChatPinState) *protocol.ChatPinState {
	if state == nil {
		return nil
	}
	return &protocol.ChatPinState{
		ChatId:   int64(state.ChatID),
		IsPinned: state.IsPinned,
	}
}

func MapChatDeletedEventToProto(event *domain.ChatDeletedEvent) *protocol.ChatDeletedEvent {
	if event == nil {
		return nil
	}
	return &protocol.ChatDeletedEvent{
		Type:        event.Type,
		ChatId:      int64(event.ChatID),
		ForEveryone: event.ForEveryone,
		DeletedAt:   MapTimeToProto(event.DeletedAt),
	}
}

func MapDraftToProto(draft *domain.Draft) *protocol.Draft {
	if draft == nil {
		return nil
	}
	return &protocol.Draft{
		ChatId:    int64(draft.ChatID),
		Content:   draft.Content,
		UpdatedAt: MapTimeToProto(draft.UpdatedAt),
	}
}

func MapLinkPreviewStateToProto(state *domain.LinkPreviewState) *protocol.LinkPreviewState {
	if state == nil {
		return nil
	}
	return &protocol.LinkPreviewState{
		ChatId:  int64(state.ChatID),
		Url:     state.URL,
		Status:  state.Status,
		Preview: MapLinkPreviewToProto(state.Preview),
		Error:   state.Error,
	}
}
