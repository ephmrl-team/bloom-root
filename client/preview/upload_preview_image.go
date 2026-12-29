package preview

import (
	"context"
	"os"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/imageutil"
	"github.com/ephmrl-team/bloom-root/linkpreview"
	"github.com/ephmrl-team/bloom-root/mediautil"
)

func (c *PreviewClient) uploadPreviewImage(ctx context.Context, creds *domain.SavedCredentials, imageURL string) (*domain.MediaEnvelopeAttachment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, _, err := linkpreview.DownloadImage(ctx, imageURL)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	compressed, mimeType, err := imageutil.Compress(body, imageutil.DefaultMaxSide, imageutil.DefaultQuality)
	if err != nil {
		return nil, err
	}
	body = compressed
	root := c.runtime.StoragePath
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
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	attachment, err := c.runtime.Media.UploadMediaWithCredentials(ctx, creds, &domain.MediaUploadInput{
		Path:     imagePath,
		Name:     "preview.jpg",
		MimeType: mimeType,
		Kind:     domain.MediaKindImage,
	})
	if err != nil {
		return nil, err
	}
	keyValue, err := c.runtime.Database.GetMediaKey(attachment.ID)
	if err != nil {
		return nil, err
	}
	normalized, err := mediautil.NormalizeEnvelopeAttachment(domain.MediaEnvelopeAttachment{
		MediaAttachment: *attachment,
		FileKey:         keyValue,
	})
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
