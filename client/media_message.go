package client

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) SendMessageWithAttachmentsProto(token *CancelToken, chatID, replyToID int, caption string, attachmentsProto []byte, clientMessageID string) ([]byte, error) {
	var payload protocol.MediaAttachmentList
	if err := protocol.Unmarshal(attachmentsProto, &payload); err != nil {
		return nil, err
	}
	attachments := mappers.MapProtoToMediaAttachments(payload.Attachments)
	return c.SendMessageWithAttachmentsWithClientID(token, chatID, replyToID, caption, attachments, clientMessageID)
}

func (c *BloomClient) SendMessageWithAttachments(token *CancelToken, chatID int, replyToID int, caption string, attachments []domain.MediaAttachment) ([]byte, error) {
	return c.SendMessageWithAttachmentsWithClientID(token, chatID, replyToID, caption, attachments, "")
}

func (c *BloomClient) SendMessageWithAttachmentsWithClientID(
	token *CancelToken,
	chatID int,
	replyToID int,
	caption string,
	attachments []domain.MediaAttachment,
	clientMessageID string,
) ([]byte, error) {
	logger.Info("media", "sending message with attachments", "chat_id", chatID, "reply_id", replyToID, "count", len(attachments))

	if _, err := c.getCredentials(); err != nil {
		logger.Error("media", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if len(attachments) == 0 {
		return c.sendMessageProto(token, chatID, replyToID, caption, clientMessageID)
	}

	normalized := make([]domain.MediaEnvelopeAttachment, 0, len(attachments))
	for i := range attachments {
		attachment, err := normalizeMediaAttachment(attachments[i])
		if err != nil {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "error", err)
			return nil, fmt.Errorf("%w: attachment %d", err, i)
		}
		keyValue, err := c.database.GetMediaKey(attachment.ID)
		if err != nil {
			logger.Error("media", "message send key load failed", "chat_id", chatID, "index", i, "error", err)
			return nil, err
		}
		if keyValue == "" {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "reason", "media key not found")
			return nil, fmt.Errorf("%w: attachment %d", domain.ErrInvalidMediaKey, i)
		}
		fileKey, err := decodeMediaFileKey(keyValue)
		if err != nil {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "error", err)
			return nil, fmt.Errorf("%w: attachment %d", err, i)
		}
		envelopeAttachment, err := normalizeMediaEnvelopeAttachment(domain.MediaEnvelopeAttachment{
			MediaAttachment: attachment,
			FileKey:         base64.StdEncoding.EncodeToString(fileKey),
		})
		if err != nil {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "error", err)
			return nil, fmt.Errorf("%w: attachment %d", err, i)
		}
		normalized = append(normalized, envelopeAttachment)
	}

	envelope := domain.MediaEnvelope{
		Type:        domain.MediaEnvelopeType,
		Version:     domain.MediaEnvelopeVersion,
		Text:        caption,
		Attachments: normalized,
	}
	envelopeJSON, err := json.Marshal(envelope)
	if err != nil {
		logger.Error("media", "message envelope marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if len(envelopeJSON) > domain.MaxMediaEnvelopeSize {
		logger.Error("media", "message send failed", "chat_id", chatID, "envelope_size", len(envelopeJSON))
		return nil, domain.ErrMediaEnvelopeTooLarge
	}

	return c.sendMessageProto(token, chatID, replyToID, string(envelopeJSON), clientMessageID)
}
