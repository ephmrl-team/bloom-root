package media

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/ephmrl-team/bloom-root/thumbhash"
)

func (c *MediaClient) UploadMediaProto(token *core.CancelToken, inputProto []byte) ([]byte, error) {
	var payload protocol.MediaUploadInput
	if err := protocol.Unmarshal(inputProto, &payload); err != nil {
		return nil, err
	}
	input := mappers.MapProtoToMediaUploadInput(&payload)
	return c.UploadMedia(token, input)
}

func (c *MediaClient) UploadMedia(token *core.CancelToken, input *domain.MediaUploadInput) ([]byte, error) {
	logger.Info("media", "upload started")

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("media", "upload failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	attachment, err := c.UploadMediaWithCredentials(token.Context(), creds, input)
	if err != nil {
		return nil, err
	}
	attachmentProto, err := protocol.Marshal(mappers.MapMediaAttachmentToProto(attachment))
	if err != nil {
		logger.Error("media", "upload marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	return attachmentProto, nil
}

func (c *MediaClient) UploadMediaWithCredentials(ctx context.Context, creds *domain.SavedCredentials, input *domain.MediaUploadInput) (*domain.MediaAttachment, error) {
	result, err := c.UploadMediaWithResult(ctx, creds, input)
	if err != nil {
		return nil, err
	}
	return result.Attachment, nil
}

func (c *MediaClient) UploadMediaWithResult(ctx context.Context, creds *domain.SavedCredentials, input *domain.MediaUploadInput) (*domain.MediaUploadResult, error) {
	if input == nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "input is nil")
		return nil, domain.ErrInvalidMedia
	}

	sourcePath := strings.TrimSpace(input.Path)
	if sourcePath == "" {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "path is empty")
		return nil, domain.ErrInvalidMedia
	}
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if !sourceInfo.Mode().IsRegular() {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "source is not a regular file")
		return nil, domain.ErrInvalidMedia
	}
	plainSize := sourceInfo.Size()
	if plainSize <= 0 {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "file is empty")
		return nil, domain.ErrMediaEmpty
	}
	if plainSize > domain.MaxMediaFileSize {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "size", plainSize)
		return nil, domain.ErrMediaTooLarge
	}

	name := mediautil.SanitizeFilename(input.Name)
	if strings.TrimSpace(input.Name) == "" {
		name = mediautil.SanitizeFilename(filepath.Base(sourcePath))
	}
	mimeType := mediautil.MIMEType(sourcePath, input.MimeType)
	kind, err := mediautil.KindForMIME(mimeType, input.Kind)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	width := input.Width
	height := input.Height
	if width < 0 || height < 0 || input.DurationMs < 0 {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "invalid media metadata")
		return nil, domain.ErrInvalidMedia
	}

	thumbnailHash := ""
	thumbnailWidth := 0
	thumbnailHeight := 0
	if strings.TrimSpace(input.ThumbnailData) != "" {
		thumbnailBytes, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(input.ThumbnailData))
		if decodeErr != nil {
			thumbnailBytes, decodeErr = base64.RawStdEncoding.DecodeString(strings.TrimSpace(input.ThumbnailData))
		}
		if decodeErr != nil || len(thumbnailBytes) == 0 || len(thumbnailBytes) > domain.MaxMediaThumbnailSize {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "invalid thumbnail data")
			return nil, fmt.Errorf("%w: invalid thumbnail data", domain.ErrMediaThumbhash)
		}
		thumbnailHash, thumbnailWidth, thumbnailHeight, err = thumbhash.EncodeBytes(thumbnailBytes)
		if err != nil {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, err)
		}
	}

	thumbhashValue := ""
	if strings.TrimSpace(input.Thumbhash) != "" {
		thumbhashValue, err = thumbhash.Normalize(input.Thumbhash)
		if err != nil {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, err)
		}
		if kind == domain.MediaKindImage && (width == 0 || height == 0) {
			if imageWidth, imageHeight, decodeErr := thumbhash.DimensionsFile(sourcePath); decodeErr == nil {
				if width == 0 {
					width = imageWidth
				}
				if height == 0 {
					height = imageHeight
				}
			}
		}
	} else if thumbnailHash != "" {
		thumbhashValue = thumbnailHash
		if width == 0 {
			width = thumbnailWidth
		}
		if height == 0 {
			height = thumbnailHeight
		}
	} else if kind == domain.MediaKindImage {
		computed, imageWidth, imageHeight, encodeErr := thumbhash.EncodeFile(sourcePath)
		if encodeErr != nil {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "error", encodeErr)
			return nil, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, encodeErr)
		}
		thumbhashValue = computed
		if width == 0 {
			width = imageWidth
		}
		if height == 0 {
			height = imageHeight
		}
	} else if kind == domain.MediaKindVideo {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "missing video thumbnail")
		return nil, fmt.Errorf("%w: thumbnail_data is required for video", domain.ErrMediaThumbhash)
	}

	fileID, err := bloomcrypto.RandomBytes(16)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	fileKey, err := bloomcrypto.RandomBytes(32)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	contentKey, err := bloomcrypto.RandomBytes(32)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(fileKey)

	contentKeyHex := hex.EncodeToString(contentKey)
	fileIDHex := hex.EncodeToString(fileID)

	root := c.runtime.StoragePath
	if root == "" {
		root = os.TempDir()
	}
	tempDir := filepath.Join(root, "media-tmp")
	if err := os.MkdirAll(tempDir, 0o700); err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	tempFile, err := os.CreateTemp(tempDir, "enc-*.tmp")
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	encryptedPath := tempFile.Name()
	_ = tempFile.Close()
	defer os.Remove(encryptedPath)

	encryptedSize, err := bloomcrypto.EncryptMediaFile(sourcePath, encryptedPath, fileID, fileKey, domain.MediaChunkSize)
	if err != nil {
		logger.Error("media", "upload encrypt failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	expectedEncryptedSize := bloomcrypto.MediaEncryptedSize(plainSize, domain.MediaChunkSize)
	if encryptedSize != expectedEncryptedSize || encryptedSize <= 0 || encryptedSize > domain.MaxMediaBlobSize {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "invalid encrypted size", "size", encryptedSize)
		return nil, domain.ErrInvalidMedia
	}

	presigned, err := c.runtime.MediaManager.Presign(ctx, contentKeyHex, encryptedSize)
	if err != nil {
		logger.Error("media", "upload presign failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if presigned == nil || presigned.Upload == nil || presigned.Upload.URL == "" {
		logger.Error("media", "upload presign failed", "user_id", creds.UserID, "reason", "invalid presign response")
		return nil, domain.ErrInvalidMedia
	}

	encryptedFile, err := os.Open(encryptedPath)
	if err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	uploadErr := c.runtime.MediaManager.Upload(ctx, presigned.Upload, encryptedFile, encryptedSize, func(received, total int64) {
		totalSize := encryptedSize
		if totalSize <= 0 {
			totalSize = total
		}
		c.notifyMediaProgress(core.MediaProgressEvent{
			Type:     core.MediaProgressUpload,
			FileID:   fileIDHex,
			Received: received,
			Total:    totalSize,
		})
	})
	_ = encryptedFile.Close()
	if uploadErr != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", uploadErr)
		return nil, uploadErr
	}

	fileURL := presigned.FileURL
	if fileURL == "" {
		logger.Error("media", "upload presign failed", "user_id", creds.UserID, "reason", "missing file url")
		return nil, domain.ErrInvalidMedia
	}

	attachment := domain.MediaAttachment{
		ID:            fileIDHex,
		Kind:          kind,
		Name:          name,
		MimeType:      mimeType,
		Size:          plainSize,
		Width:         width,
		Height:        height,
		DurationMs:    input.DurationMs,
		Thumbhash:     thumbhashValue,
		Waveform:      input.Waveform,
		FileURL:       fileURL,
		EncryptedSize: encryptedSize,
		ChunkSize:     domain.MediaChunkSize,
	}

	meta, err := mediautil.EncryptMetadata(creds, contentKeyHex, attachment, fileKey)
	if err != nil {
		logger.Error("media", "upload metadata encrypt failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	confirmed, err := c.runtime.MediaManager.Confirm(ctx, contentKeyHex, meta)
	if err != nil {
		logger.Error("media", "upload confirm failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if confirmed == nil {
		logger.Error("media", "upload confirm failed", "user_id", creds.UserID, "reason", "empty confirm response")
		return nil, domain.ErrInvalidMedia
	}
	if confirmed.FileURL != "" {
		attachment.FileURL = confirmed.FileURL
	}
	confirmedSize := confirmed.Size
	if confirmedSize <= 0 {
		confirmedSize = encryptedSize
	}
	if confirmedSize <= 0 || confirmedSize > domain.MaxMediaBlobSize {
		logger.Error("media", "upload confirm failed", "user_id", creds.UserID, "reason", "invalid encrypted size", "size", confirmedSize)
		return nil, domain.ErrInvalidMedia
	}
	attachment.EncryptedSize = confirmedSize

	fileKeyEncoded := base64.StdEncoding.EncodeToString(fileKey)
	if err := c.runtime.Database.SaveMediaKey(fileIDHex, fileKeyEncoded); err != nil {
		logger.Error("media", "upload key save failed", "user_id", creds.UserID, "file_id", fileIDHex, "error", err)
		return nil, err
	}

	logger.Success("media", "upload completed", "user_id", creds.UserID, "file_id", attachment.ID, "size", plainSize, "encrypted_size", confirmedSize)

	return &domain.MediaUploadResult{
		Attachment: &attachment,
		UploadID:   confirmed.UploadID,
		ContentKey: contentKeyHex,
	}, nil
}
