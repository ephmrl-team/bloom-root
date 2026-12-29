package client

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) UploadMediaProto(token *CancelToken, inputProto []byte) ([]byte, error) {
	var payload protocol.MediaUploadInput
	if err := protocol.Unmarshal(inputProto, &payload); err != nil {
		return nil, err
	}
	input := mappers.MapProtoToMediaUploadInput(&payload)
	return c.UploadMedia(token, input)
}

func (c *BloomClient) UploadMedia(token *CancelToken, input *domain.MediaUploadInput) ([]byte, error) {
	logger.Info("media", "upload started")

	creds, err := c.loadMediaCredentials()
	if err != nil {
		logger.Error("media", "upload failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	attachment, err := c.uploadMedia(token.context(), creds, input)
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

func (c *BloomClient) uploadMedia(ctx context.Context, creds *domain.SavedCredentials, input *domain.MediaUploadInput) (*domain.MediaAttachment, error) {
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

	name := sanitizeMediaFilename(input.Name)
	if strings.TrimSpace(input.Name) == "" {
		name = sanitizeMediaFilename(filepath.Base(sourcePath))
	}
	mimeType := mediaMimeType(sourcePath, input.MimeType)
	kind, err := mediaKindForMime(mimeType, input.Kind)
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
		if decodeErr != nil || len(thumbnailBytes) == 0 || len(thumbnailBytes) > 4<<20 {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "reason", "invalid thumbnail data")
			return nil, fmt.Errorf("%w: invalid thumbnail data", domain.ErrMediaThumbhash)
		}
		thumbnailHash, thumbnailWidth, thumbnailHeight, err = encodeThumbhashBytes(thumbnailBytes)
		if err != nil {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, err)
		}
	}

	thumbhashValue := ""
	if strings.TrimSpace(input.Thumbhash) != "" {
		thumbhashValue, err = thumbhashNormalize(input.Thumbhash)
		if err != nil {
			logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, err)
		}
		if kind == domain.MediaKindImage && (width == 0 || height == 0) {
			if file, openErr := os.Open(sourcePath); openErr == nil {
				if config, _, decodeErr := image.DecodeConfig(file); decodeErr == nil {
					if width == 0 {
						width = config.Width
					}
					if height == 0 {
						height = config.Height
					}
				}
				_ = file.Close()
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
		computed, imageWidth, imageHeight, encodeErr := encodeThumbhashFile(sourcePath)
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

	fileID := make([]byte, 16)
	fileKey := make([]byte, 32)
	contentKey := make([]byte, 32)
	if _, err := rand.Read(fileID); err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if _, err := rand.Read(fileKey); err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if _, err := rand.Read(contentKey); err != nil {
		logger.Error("media", "upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(fileKey)

	contentKeyHex := hex.EncodeToString(contentKey)
	fileIDHex := hex.EncodeToString(fileID)

	root := c.storagePath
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

	presigned, err := c.mediaManager.Presign(ctx, contentKeyHex, encryptedSize)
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
	uploadErr := c.mediaManager.Upload(ctx, presigned.Upload, encryptedFile, encryptedSize, nil)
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

	meta, err := c.encryptMediaMetadata(creds, contentKeyHex, attachment, fileKey)
	if err != nil {
		logger.Error("media", "upload metadata encrypt failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	confirmed, err := c.mediaManager.Confirm(ctx, contentKeyHex, meta)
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
	if err := c.database.SaveMediaKey(fileIDHex, fileKeyEncoded); err != nil {
		logger.Error("media", "upload key save failed", "user_id", creds.UserID, "file_id", fileIDHex, "error", err)
		return nil, err
	}

	logger.Success("media", "upload completed", "user_id", creds.UserID, "file_id", attachment.ID, "size", plainSize, "encrypted_size", confirmedSize)

	return &attachment, nil
}
