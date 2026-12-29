package media

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) DownloadMediaProto(token *core.CancelToken, attachmentProto []byte, destinationPath string) ([]byte, error) {
	var payload protocol.MediaAttachment
	if err := protocol.Unmarshal(attachmentProto, &payload); err != nil {
		return nil, err
	}
	attachment := mappers.MapProtoToMediaAttachment(&payload)
	return c.DownloadMedia(token, attachment, destinationPath)
}

func (c *MediaClient) DownloadMedia(token *core.CancelToken, attachment *domain.MediaAttachment, destinationPath string) ([]byte, error) {
	logger.Info("media", "download started")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("media", "download failed", "error", err)
		return nil, err
	}
	if attachment == nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "reason", "attachment is nil")
		return nil, domain.ErrInvalidMediaAttachment
	}

	normalized, err := mediautil.NormalizeAttachment(*attachment)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	fileID, err := mediautil.DecodeMediaID(normalized.ID)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	keyValue, err := c.runtime.Database.GetMediaKey(normalized.ID)
	if err != nil {
		logger.Error("media", "download key load failed", "user_id", creds.UserID, "file_id", normalized.ID, "error", err)
		return nil, err
	}
	if keyValue == "" {
		logger.Error("media", "download failed", "user_id", creds.UserID, "file_id", normalized.ID, "reason", "media key not found")
		return nil, domain.ErrInvalidMediaKey
	}
	fileKey, err := mediautil.DecodeMediaFileKey(keyValue)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(fileKey)

	root := c.runtime.StoragePath
	if root == "" {
		root = os.TempDir()
	}
	destination, cached, err := mediautil.ResolveDownloadDestination(root, normalized, destinationPath)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if cached {
		resultProto, marshalErr := protocol.Marshal(mappers.MapMediaDownloadResultToProto(&domain.MediaDownloadResult{
			Path:   destination,
			Size:   normalized.Size,
			Cached: true,
		}))
		if marshalErr != nil {
			logger.Error("media", "download marshal failed", "user_id", creds.UserID, "error", marshalErr)
			return nil, marshalErr
		}
		logger.Success("media", "download cache hit", "user_id", creds.UserID, "file_id", normalized.ID)
		return resultProto, nil
	}

	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	tempFile, err := os.CreateTemp(parent, ".media-*.tmp")
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	tempPath := tempFile.Name()
	cleanup := true
	defer func() {
		_ = tempFile.Close()
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()

	body, _, err := c.runtime.MediaManager.Download(token.Context(), normalized.FileURL, func(received, total int64) {
		totalSize := normalized.EncryptedSize
		if totalSize <= 0 {
			totalSize = total
		}
		c.notifyMediaProgress(core.MediaProgressEvent{
			Type:     core.MediaProgressDownload,
			FileID:   normalized.ID,
			Received: received,
			Total:    totalSize,
		})
	})
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	_, decryptErr := bloomcrypto.DecryptMediaStream(body, tempFile, fileID, fileKey, normalized.Size, normalized.ChunkSize)
	_ = body.Close()
	if decryptErr != nil {
		logger.Error("media", "download decrypt failed", "user_id", creds.UserID, "error", decryptErr)
		return nil, fmt.Errorf("%w: %v", domain.ErrMediaDecrypt, decryptErr)
	}
	if err := tempFile.Sync(); err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if err := tempFile.Close(); err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if err := os.Chmod(tempPath, 0o600); err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if err := os.Rename(tempPath, destination); err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	cleanup = false

	resultProto, err := protocol.Marshal(mappers.MapMediaDownloadResultToProto(&domain.MediaDownloadResult{
		Path:   destination,
		Size:   normalized.Size,
		Cached: false,
	}))
	if err != nil {
		logger.Error("media", "download marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "download completed", "user_id", creds.UserID, "file_id", normalized.ID, "size", normalized.Size)

	return resultProto, nil
}
