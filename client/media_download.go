package client

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) DownloadMediaProto(token *CancelToken, attachmentProto []byte, destinationPath string) ([]byte, error) {
	var payload protocol.MediaAttachment
	if err := protocol.Unmarshal(attachmentProto, &payload); err != nil {
		return nil, err
	}
	attachment := mappers.MapProtoToMediaAttachment(&payload)
	return c.DownloadMedia(token, attachment, destinationPath)
}

func (c *BloomClient) DownloadMedia(token *CancelToken, attachment *domain.MediaAttachment, destinationPath string) ([]byte, error) {
	logger.Info("media", "download started")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("media", "download failed", "error", err)
		return nil, err
	}
	if attachment == nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "reason", "attachment is nil")
		return nil, domain.ErrInvalidMediaAttachment
	}

	normalized, err := normalizeMediaAttachment(*attachment)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	fileID, err := decodeMediaID(normalized.ID)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	keyValue, err := c.database.GetMediaKey(normalized.ID)
	if err != nil {
		logger.Error("media", "download key load failed", "user_id", creds.UserID, "file_id", normalized.ID, "error", err)
		return nil, err
	}
	if keyValue == "" {
		logger.Error("media", "download failed", "user_id", creds.UserID, "file_id", normalized.ID, "reason", "media key not found")
		return nil, domain.ErrInvalidMediaKey
	}
	fileKey, err := decodeMediaFileKey(keyValue)
	if err != nil {
		logger.Error("media", "download failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(fileKey)

	root := c.storagePath
	if root == "" {
		root = os.TempDir()
	}
	destination := strings.TrimSpace(destinationPath)
	if destination == "" {
		destination = filepath.Join(root, "media-cache", normalized.ID, sanitizeMediaFilename(normalized.Name))
		if info, statErr := os.Stat(destination); statErr == nil {
			if info.Mode().IsRegular() && info.Size() == normalized.Size {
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
		} else if !os.IsNotExist(statErr) {
			logger.Error("media", "download cache check failed", "user_id", creds.UserID, "error", statErr)
			return nil, statErr
		}
	} else if info, statErr := os.Stat(destination); statErr == nil && info.IsDir() {
		logger.Error("media", "download failed", "user_id", creds.UserID, "reason", "destination is a directory")
		return nil, domain.ErrInvalidMedia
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

	body, _, err := c.mediaManager.Download(token.context(), normalized.FileURL, nil)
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
