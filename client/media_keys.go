package client

import (
	"encoding/base64"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *BloomClient) storeMediaKeysFromContent(content []byte) {
	if c.database == nil {
		return
	}
	envelope, ok := mappers.ParseMediaEnvelope(content)
	if !ok {
		return
	}
	for i := range envelope.Attachments {
		attachment := envelope.Attachments[i]
		if attachment.ID == "" || attachment.FileKey == "" {
			continue
		}
		fileKey, err := decodeMediaFileKey(attachment.FileKey)
		if err != nil {
			continue
		}
		if err := c.database.SaveMediaKey(attachment.ID, base64.StdEncoding.EncodeToString(fileKey)); err != nil {
			logger.Warn("media", "media key cache failed", "file_id", attachment.ID, "error", err)
		}
	}
}

func (c *BloomClient) storeMediaKeysFromMessage(message *domain.Message) {
	if message == nil {
		return
	}
	c.storeMediaKeysFromContent(message.Content)
	if message.ReplyToMessage != nil {
		c.storeMediaKeysFromContent(message.ReplyToMessage.Content)
	}
}

func (c *BloomClient) storeMediaKeysFromMessages(messages []domain.Message) {
	for i := range messages {
		c.storeMediaKeysFromMessage(&messages[i])
	}
}
