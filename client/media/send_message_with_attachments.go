package media

import (
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) SendMessageWithAttachmentsProto(token *core.CancelToken, chatID, replyToID int, caption string, attachmentsProto []byte, clientMessageID string) ([]byte, error) {
	var payload protocol.MediaAttachmentList
	if err := protocol.Unmarshal(attachmentsProto, &payload); err != nil {
		return nil, err
	}
	attachments := mappers.MapProtoToMediaAttachments(payload.Attachments)
	return c.SendMessageWithAttachmentsWithClientID(token, chatID, replyToID, caption, attachments, clientMessageID)
}

func (c *MediaClient) SendMessageWithAttachments(token *core.CancelToken, chatID int, replyToID int, caption string, attachments []domain.MediaAttachment) ([]byte, error) {
	return c.SendMessageWithAttachmentsWithClientID(token, chatID, replyToID, caption, attachments, "")
}

func (c *MediaClient) SendMessageWithAttachmentsWithClientID(
	token *core.CancelToken,
	chatID int,
	replyToID int,
	caption string,
	attachments []domain.MediaAttachment,
	clientMessageID string,
) ([]byte, error) {
	logger.Info("media", "sending message with attachments", "chat_id", chatID, "reply_id", replyToID, "count", len(attachments))

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("media", "message send failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if len(attachments) == 0 {
		return c.runtime.Message.SendMessageProto(token, chatID, replyToID, caption, clientMessageID)
	}

	normalizedAttachments := make([]domain.MediaAttachment, 0, len(attachments))
	attachmentIDs := make([]string, 0, len(attachments))
	for i := range attachments {
		attachment, err := mediautil.NormalizeAttachment(attachments[i])
		if err != nil {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "error", err)
			return nil, fmt.Errorf("%w: attachment %d", err, i)
		}
		normalizedAttachments = append(normalizedAttachments, attachment)
		attachmentIDs = append(attachmentIDs, attachment.ID)
	}

	keys, err := c.runtime.Database.GetMediaKeys(attachmentIDs)
	if err != nil {
		logger.Error("media", "message send keys load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	normalized := make([]domain.MediaEnvelopeAttachment, 0, len(normalizedAttachments))
	for i, attachment := range normalizedAttachments {
		keyValue := keys[attachment.ID]
		if keyValue == "" {
			logger.Error("media", "message send failed", "chat_id", chatID, "index", i, "reason", "media key not found")
			return nil, fmt.Errorf("%w: attachment %d", domain.ErrInvalidMediaKey, i)
		}
		envelopeAttachment, err := mediautil.NormalizeEnvelopeAttachment(domain.MediaEnvelopeAttachment{
			MediaAttachment: attachment,
			FileKey:         keyValue,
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

	return c.runtime.Message.SendMessageProto(token, chatID, replyToID, string(envelopeJSON), clientMessageID)
}
