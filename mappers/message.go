package mappers

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/slipe-fun/skid-v4/pkg/messages"
)

func ParseMediaEnvelope(content []byte) (*domain.MediaEnvelope, bool) {
	var envelope domain.MediaEnvelope
	if err := json.Unmarshal(content, &envelope); err != nil {
		return nil, false
	}
	if envelope.Type != domain.MediaEnvelopeType || envelope.Version != domain.MediaEnvelopeVersion || len(envelope.Attachments) == 0 {
		return nil, false
	}
	return &envelope, true
}

func DecodeMessageContent(content []byte) (string, []domain.MediaAttachment) {
	envelope, ok := ParseMediaEnvelope(content)
	if !ok {
		return string(content), nil
	}
	attachments := make([]domain.MediaAttachment, 0, len(envelope.Attachments))
	for i := range envelope.Attachments {
		attachments = append(attachments, envelope.Attachments[i].MediaAttachment)
	}
	return envelope.Text, attachments
}

func ConvertRawMessageToEncryptedMessage(ciphertext, nonce, salt, version string) (*messages.EncryptedMessage, error) {
	versionBytes, err := base64.StdEncoding.DecodeString(version)
	if err != nil {
		return nil, err
	}

	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, err
	}

	nonceBytes, err := base64.StdEncoding.DecodeString(nonce)
	if err != nil {
		return nil, err
	}

	saltBytes, err := base64.StdEncoding.DecodeString(salt)
	if err != nil {
		return nil, err
	}

	return &messages.EncryptedMessage{
		Version:    versionBytes,
		Ciphertext: ciphertextBytes,
		Nonce:      nonceBytes,
		Salt:       saltBytes,
	}, nil
}

func MapDomainMessageToDecrypted(msg *domain.Message) domain.DecryptedMessageWithReply {
	createdAt := msg.CreatedAt
	if createdAt.IsZero() && msg.Timestamp != 0 {
		createdAt = time.UnixMilli(msg.Timestamp).UTC()
	}
	timestamp := msg.Timestamp
	if timestamp == 0 && !createdAt.IsZero() {
		timestamp = createdAt.UnixMilli()
	}

	content, attachments := DecodeMessageContent(msg.Content)
	decrypted := domain.DecryptedMessageWithReply{
		DecryptedMessage: domain.DecryptedMessage{
			ID:              msg.ID,
			ChatID:          msg.ChatID,
			Content:         content,
			Attachments:     attachments,
			AuthorID:        msg.AuthorID,
			Timestamp:       timestamp,
			CreatedAt:       createdAt,
			ThreadRootID:    msg.ThreadRootID,
			Thread:          msg.Thread,
			ClientMessageID: msg.ClientMessageID,
		},
	}

	if msg.ReplyToMessage != nil {
		replyCreatedAt := msg.ReplyToMessage.CreatedAt
		if replyCreatedAt.IsZero() && msg.ReplyToMessage.Timestamp != 0 {
			replyCreatedAt = time.UnixMilli(msg.ReplyToMessage.Timestamp).UTC()
		}
		replyTimestamp := msg.ReplyToMessage.Timestamp
		if replyTimestamp == 0 && !replyCreatedAt.IsZero() {
			replyTimestamp = replyCreatedAt.UnixMilli()
		}

		replyContent, replyAttachments := DecodeMessageContent(msg.ReplyToMessage.Content)
		decrypted.ReplyTo = &domain.DecryptedMessage{
			ID:              msg.ReplyToMessage.ID,
			ChatID:          msg.ChatID,
			Content:         replyContent,
			Attachments:     replyAttachments,
			AuthorID:        msg.ReplyToMessage.AuthorID,
			Timestamp:       replyTimestamp,
			CreatedAt:       replyCreatedAt,
			ThreadRootID:    msg.ReplyToMessage.ThreadRootID,
			Thread:          msg.ReplyToMessage.Thread,
			ClientMessageID: msg.ReplyToMessage.ClientMessageID,
		}
	}

	return decrypted
}

func MapDomainMessagesToDecrypted(messages []domain.Message) []domain.DecryptedMessageWithReply {
	var result []domain.DecryptedMessageWithReply
	for i := range messages {
		result = append(result, MapDomainMessageToDecrypted(&messages[i]))
	}
	return result
}
