package preview

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/linkpreview"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *PreviewClient) PrepareMessageContent(chatID int, content string) string {
	envelope, isEnvelope := mappers.ParseMediaEnvelope([]byte(content))
	if isEnvelope && envelope.Preview != nil {
		return content
	}
	text := content
	if isEnvelope {
		text = envelope.Text
	}
	urls := linkpreview.ExtractURLs(text, 100)
	if len(urls) == 0 {
		return content
	}

	preview := c.linkPreviewSnapshot(chatID, urls)
	if preview == nil {
		return content
	}

	result := domain.MediaEnvelope{
		Type:    domain.MediaEnvelopeType,
		Version: domain.MediaEnvelopeVersion,
		Text:    content,
	}
	if isEnvelope {
		result = *envelope
	}
	result.Preview = preview
	encoded, err := json.Marshal(result)
	if err != nil {
		logger.Warn("preview", "link preview marshal failed", "error", err)
		return content
	}
	if len(encoded) > domain.MaxMediaEnvelopeSize {
		logger.Warn("preview", "link preview skipped", "reason", "envelope too large", "size", len(encoded))
		return content
	}
	return string(encoded)
}
