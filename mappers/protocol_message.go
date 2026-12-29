package mappers

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func intPtrToInt64(value *int) *int64 {
	if value == nil {
		return nil
	}
	mapped := int64(*value)
	return &mapped
}

func int64PtrToInt(value *int64) *int {
	if value == nil {
		return nil
	}
	mapped := int(*value)
	return &mapped
}

func intsToInt64(values []int) []int64 {
	mapped := make([]int64, 0, len(values))
	for _, value := range values {
		mapped = append(mapped, int64(value))
	}
	return mapped
}

func MapMediaAttachmentToProto(attachment *domain.MediaAttachment) *protocol.MediaAttachment {
	if attachment == nil {
		return nil
	}
	return &protocol.MediaAttachment{
		Id:            attachment.ID,
		Kind:          attachment.Kind,
		Name:          attachment.Name,
		MimeType:      attachment.MimeType,
		Size:          attachment.Size,
		Width:         int64(attachment.Width),
		Height:        int64(attachment.Height),
		DurationMs:    attachment.DurationMs,
		Thumbhash:     attachment.Thumbhash,
		Waveform:      attachment.Waveform,
		FileUrl:       attachment.FileURL,
		EncryptedSize: attachment.EncryptedSize,
		ChunkSize:     int64(attachment.ChunkSize),
	}
}

func MapProtoToMediaAttachment(attachment *protocol.MediaAttachment) *domain.MediaAttachment {
	if attachment == nil {
		return nil
	}
	return &domain.MediaAttachment{
		ID:            attachment.GetId(),
		Kind:          attachment.GetKind(),
		Name:          attachment.GetName(),
		MimeType:      attachment.GetMimeType(),
		Size:          attachment.GetSize(),
		Width:         int(attachment.GetWidth()),
		Height:        int(attachment.GetHeight()),
		DurationMs:    attachment.GetDurationMs(),
		Thumbhash:     attachment.GetThumbhash(),
		Waveform:      attachment.GetWaveform(),
		FileURL:       attachment.GetFileUrl(),
		EncryptedSize: attachment.GetEncryptedSize(),
		ChunkSize:     int(attachment.GetChunkSize()),
	}
}

func MapMediaAttachmentsToProto(attachments []domain.MediaAttachment) []*protocol.MediaAttachment {
	mapped := make([]*protocol.MediaAttachment, 0, len(attachments))
	for index := range attachments {
		mapped = append(mapped, MapMediaAttachmentToProto(&attachments[index]))
	}
	return mapped
}

func MapProtoToMediaAttachments(attachments []*protocol.MediaAttachment) []domain.MediaAttachment {
	mapped := make([]domain.MediaAttachment, 0, len(attachments))
	for _, attachment := range attachments {
		if attachment == nil {
			continue
		}
		mapped = append(mapped, *MapProtoToMediaAttachment(attachment))
	}
	return mapped
}

func MapLinkPreviewToProto(preview *domain.LinkPreview) *protocol.LinkPreview {
	if preview == nil {
		return nil
	}
	return &protocol.LinkPreview{
		Url:         preview.URL,
		Title:       preview.Title,
		Description: preview.Description,
		SiteName:    preview.SiteName,
		Image:       MapMediaAttachmentToProto(preview.Image),
	}
}

func MapThreadInfoToProto(thread *domain.ThreadInfo) *protocol.ThreadInfo {
	if thread == nil {
		return nil
	}
	return &protocol.ThreadInfo{
		RootId:      int64(thread.RootID),
		ReplyCount:  int64(thread.ReplyCount),
		LastReplyId: int64(thread.LastReplyID),
	}
}

func MapDecryptedMessageToProto(message *domain.DecryptedMessage) *protocol.DecryptedMessage {
	if message == nil {
		return nil
	}
	return &protocol.DecryptedMessage{
		Id:              int64(message.ID),
		ChatId:          int64(message.ChatID),
		Content:         message.Content,
		Attachments:     MapMediaAttachmentsToProto(message.Attachments),
		Preview:         MapLinkPreviewToProto(message.Preview),
		AuthorId:        message.AuthorID,
		Timestamp:       message.Timestamp,
		CreatedAt:       MapTimeToProto(message.CreatedAt),
		ThreadRootId:    intPtrToInt64(message.ThreadRootID),
		Thread:          MapThreadInfoToProto(message.Thread),
		ClientMessageId: message.ClientMessageID,
	}
}

func MapDecryptedMessageWithReplyToProto(message *domain.DecryptedMessageWithReply) *protocol.DecryptedMessageWithReply {
	if message == nil {
		return nil
	}
	return &protocol.DecryptedMessageWithReply{
		Message: MapDecryptedMessageToProto(&message.DecryptedMessage),
		ReplyTo: MapDecryptedMessageToProto(message.ReplyTo),
		SeenAt:  MapTimePtrToProto(message.SeenAt),
	}
}

func MapDecryptedMessagesToProto(messages []domain.DecryptedMessageWithReply) *protocol.MessageList {
	list := &protocol.MessageList{
		Messages: make([]*protocol.DecryptedMessageWithReply, 0, len(messages)),
	}
	for index := range messages {
		list.Messages = append(list.Messages, MapDecryptedMessageWithReplyToProto(&messages[index]))
	}
	return list
}

func MapMessageDeletedEventToProto(event *domain.MessageDeletedEvent) *protocol.MessageDeletedEvent {
	if event == nil {
		return nil
	}
	return &protocol.MessageDeletedEvent{
		Type:        event.Type,
		Id:          int64(event.ID),
		ChatId:      int64(event.ChatID),
		MessageIds:  intsToInt64(event.MessageIDs),
		ForEveryone: event.ForEveryone,
		DeletedAt:   MapTimeToProto(event.DeletedAt),
	}
}

func MapMarkMessagesSeenResponseToProto(response *domain.MarkMessagesSeenResponse) *protocol.MarkMessagesSeenResponse {
	if response == nil {
		return nil
	}
	return &protocol.MarkMessagesSeenResponse{
		Type:              response.Type,
		UserId:            response.UserID,
		ChatId:            int64(response.ChatID),
		SeenAt:            MapTimeToProto(response.SeenAt),
		LastReadMessageId: int64(response.LastReadMessageID),
		Messages:          intsToInt64(response.Messages),
	}
}

func MapUnsentMessageToProto(message *domain.UnsentMessage) *protocol.UnsentMessage {
	if message == nil {
		return nil
	}
	return &protocol.UnsentMessage{
		Id:              message.ID,
		ChatId:          int64(message.ChatID),
		ReplyTo:         intPtrToInt64(message.ReplyTo),
		Content:         message.Content,
		Attachments:     MapMediaAttachmentsToProto(message.Attachments),
		Preview:         MapLinkPreviewToProto(message.Preview),
		ClientMessageId: message.ClientMessageID,
		Timestamp:       message.Timestamp,
		CreatedAt:       MapTimeToProto(message.CreatedAt),
	}
}

func MapUnsentMessagesToProto(messages []domain.UnsentMessage) *protocol.UnsentMessageList {
	list := &protocol.UnsentMessageList{
		Messages: make([]*protocol.UnsentMessage, 0, len(messages)),
	}
	for index := range messages {
		list.Messages = append(list.Messages, MapUnsentMessageToProto(&messages[index]))
	}
	return list
}
