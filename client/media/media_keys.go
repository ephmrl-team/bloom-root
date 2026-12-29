package media

import (
	"encoding/base64"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
)

func (c *MediaClient) collectMediaKeysFromContent(content []byte, keys map[string]string) {
	envelope, ok := mappers.ParseMediaEnvelope(content)
	if !ok {
		return
	}
	for _, attachment := range mappers.AllEnvelopeAttachments(envelope) {
		if attachment.ID == "" || attachment.FileKey == "" {
			continue
		}
		fileKey, err := mediautil.DecodeMediaFileKey(attachment.FileKey)
		if err != nil {
			continue
		}
		keys[attachment.ID] = base64.StdEncoding.EncodeToString(fileKey)
	}
}

func (c *MediaClient) saveMediaKeys(keys map[string]string) {
	if c.runtime.Database == nil || len(keys) == 0 {
		return
	}
	if err := c.runtime.Database.SaveMediaKeys(keys); err != nil {
		logger.Warn("media", "media keys cache failed", "count", len(keys), "error", err)
	}
}

func (c *MediaClient) StoreMediaKeysFromContent(content []byte) {
	if c.runtime.Database == nil {
		return
	}
	keys := make(map[string]string)
	c.collectMediaKeysFromContent(content, keys)
	c.saveMediaKeys(keys)
}

func (c *MediaClient) StoreMediaKeysFromMessage(message *domain.Message) {
	if message == nil || c.runtime.Database == nil {
		return
	}
	keys := make(map[string]string)
	c.collectMediaKeysFromContent(message.Content, keys)
	if message.ReplyToMessage != nil {
		c.collectMediaKeysFromContent(message.ReplyToMessage.Content, keys)
	}
	c.saveMediaKeys(keys)
}

func (c *MediaClient) StoreMediaKeysFromMessages(messages []domain.Message) {
	if c.runtime.Database == nil {
		return
	}
	keys := make(map[string]string)
	for i := range messages {
		c.collectMediaKeysFromContent(messages[i].Content, keys)
		if messages[i].ReplyToMessage != nil {
			c.collectMediaKeysFromContent(messages[i].ReplyToMessage.Content, keys)
		}
	}
	c.saveMediaKeys(keys)
}
