package client

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/linkpreview"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *BloomClient) prepareMessageContent(ctx context.Context, content string) string {
	envelope, isEnvelope := mappers.ParseMediaEnvelope([]byte(content))
	if isEnvelope && envelope.Preview != nil {
		return content
	}
	text := content
	if isEnvelope {
		text = envelope.Text
	}
	urls := linkpreview.ExtractURLs(text, 1)
	if len(urls) == 0 {
		return content
	}

	metadata, err := linkpreview.Fetch(ctx, urls[0])
	if err != nil {
		logger.Warn("preview", "link preview fetch failed", "error", err)
		return content
	}

	preview := domain.MediaEnvelopePreview{
		URL:         metadata.URL,
		Title:       metadata.Title,
		Description: metadata.Description,
		SiteName:    metadata.SiteName,
	}
	if metadata.ImageURL != "" {
		creds, err := c.loadMediaCredentials()
		if err != nil {
			logger.Warn("preview", "link preview credentials load failed", "error", err)
		} else {
			defer bloomcrypto.Zero(creds.MasterKey)
			image, err := c.uploadPreviewImage(ctx, creds, metadata.ImageURL)
			if err != nil {
				logger.Warn("preview", "link preview image upload failed", "error", err)
			} else {
				preview.Image = image
			}
		}
	}

	result := domain.MediaEnvelope{
		Type:    domain.MediaEnvelopeType,
		Version: domain.MediaEnvelopeVersion,
		Text:    content,
	}
	if isEnvelope {
		result = *envelope
	}
	result.Preview = &preview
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

func (c *BloomClient) uploadPreviewImage(ctx context.Context, creds *domain.SavedCredentials, imageURL string) (*domain.MediaEnvelopeAttachment, error) {
	body, mimeType, err := linkpreview.DownloadImage(ctx, imageURL)
	if err != nil {
		return nil, err
	}
	root := c.storagePath
	if root == "" {
		root = os.TempDir()
	}
	tempDir := filepath.Join(root, "media-tmp")
	if err := os.MkdirAll(tempDir, 0o700); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(tempDir, "preview-*.tmp")
	if err != nil {
		return nil, err
	}
	imagePath := file.Name()
	defer os.Remove(imagePath)
	_, writeErr := file.Write(body)
	closeErr := file.Close()
	if writeErr != nil {
		return nil, writeErr
	}
	if closeErr != nil {
		return nil, closeErr
	}

	attachment, err := c.uploadMedia(ctx, creds, &domain.MediaUploadInput{
		Path:     imagePath,
		Name:     "preview",
		MimeType: mimeType,
		Kind:     domain.MediaKindImage,
	})
	if err != nil {
		return nil, err
	}
	keyValue, err := c.database.GetMediaKey(attachment.ID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeMediaEnvelopeAttachment(domain.MediaEnvelopeAttachment{
		MediaAttachment: *attachment,
		FileKey:         keyValue,
	})
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
