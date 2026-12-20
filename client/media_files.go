package client

import (
	"encoding/json"
	"fmt"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *BloomClient) GetMediaQuota(token *CancelToken) ([]byte, error) {
	logger.Info("media", "loading quota")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("media", "quota load failed", "error", err)
		return nil, err
	}

	quota, err := c.mediaManager.Quota(token.context())
	if err != nil {
		logger.Error("media", "quota load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if quota == nil {
		logger.Error("media", "quota load failed", "user_id", creds.UserID, "reason", "empty quota response")
		return nil, domain.ErrInvalidMedia
	}

	quotaJSON, err := json.Marshal(quota)
	if err != nil {
		logger.Error("media", "quota marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "quota loaded", "user_id", creds.UserID, "used", quota.Total.Used, "remaining", quota.Total.Remaining)

	return quotaJSON, nil
}

func (c *BloomClient) ListMediaFiles(token *CancelToken, limit int, beforeID int64) ([]byte, error) {
	logger.Info("media", "listing files", "limit", limit, "before_id", beforeID)

	creds, err := c.loadMediaCredentials()
	if err != nil {
		logger.Error("media", "file list failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	list, err := c.mediaManager.ListFiles(token.context(), limit, beforeID)
	if err != nil {
		logger.Error("media", "file list failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if list == nil {
		list = &domain.MediaFileList{}
	}
	if list.Items == nil {
		list.Items = []domain.MediaFile{}
	}
	for i := range list.Items {
		item := &list.Items[i]
		contentKey := item.Key
		meta := item.Meta
		item.Key = ""
		item.Meta = ""
		if contentKey == "" || meta == "" {
			continue
		}
		attachment, decryptErr := c.decryptMediaMetadata(creds, contentKey, meta)
		if decryptErr != nil {
			logger.Warn("media", "file metadata decrypt failed", "user_id", creds.UserID, "upload_id", item.ID, "error", decryptErr)
			continue
		}
		if err := c.database.SaveMediaKey(attachment.ID, attachment.FileKey); err != nil {
			logger.Warn("media", "file metadata key save failed", "user_id", creds.UserID, "upload_id", item.ID, "error", err)
		}
		public := attachment.MediaAttachment
		item.Attachment = &public
	}

	listJSON, err := json.Marshal(list)
	if err != nil {
		logger.Error("media", "file list marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "files listed", "user_id", creds.UserID, "count", len(list.Items), "has_more", list.HasMore)

	return listJSON, nil
}

func (c *BloomClient) DeleteMediaFile(token *CancelToken, uploadID int64) ([]byte, error) {
	logger.Info("media", "deleting file", "upload_id", uploadID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("media", "file delete failed", "error", err)
		return nil, err
	}
	if uploadID <= 0 {
		logger.Error("media", "file delete failed", "user_id", creds.UserID, "reason", "invalid upload id")
		return nil, domain.ErrInvalidMedia
	}

	if err := c.mediaManager.DeleteFile(token.context(), uploadID); err != nil {
		logger.Error("media", "file delete failed", "user_id", creds.UserID, "upload_id", uploadID, "error", err)
		return nil, err
	}

	resultJSON, err := json.Marshal(map[string]any{
		"deleted": true,
		"id":      uploadID,
	})
	if err != nil {
		logger.Error("media", "file delete marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "file deleted", "user_id", creds.UserID, "upload_id", uploadID)

	return resultJSON, nil
}

func (c *BloomClient) DeleteMediaAttachmentJSON(token *CancelToken, attachmentJSON string) ([]byte, error) {
	var attachment domain.MediaAttachment
	if err := json.Unmarshal([]byte(attachmentJSON), &attachment); err != nil {
		return nil, err
	}
	return c.DeleteMediaAttachment(token, &attachment)
}

func (c *BloomClient) DeleteMediaAttachment(token *CancelToken, attachment *domain.MediaAttachment) ([]byte, error) {
	logger.Info("media", "deleting attachment")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("media", "attachment delete failed", "error", err)
		return nil, err
	}
	if attachment == nil {
		logger.Error("media", "attachment delete failed", "user_id", creds.UserID, "reason", "attachment is nil")
		return nil, domain.ErrInvalidMediaAttachment
	}
	if attachment.FileURL == "" {
		logger.Error("media", "attachment delete failed", "user_id", creds.UserID, "reason", "missing attachment reference")
		return nil, domain.ErrInvalidMediaAttachment
	}

	ctx := token.context()
	var cursor int64
	for {
		list, err := c.mediaManager.ListFiles(ctx, 200, cursor)
		if err != nil {
			logger.Error("media", "attachment delete list failed", "user_id", creds.UserID, "error", err)
			return nil, err
		}
		if list == nil {
			break
		}
		for i := range list.Items {
			item := list.Items[i]
			if item.FileURL != attachment.FileURL {
				continue
			}
			if err := c.mediaManager.DeleteFile(ctx, item.ID); err != nil {
				logger.Error("media", "attachment delete failed", "user_id", creds.UserID, "upload_id", item.ID, "error", err)
				return nil, err
			}
			if _, err := decodeMediaID(attachment.ID); err == nil {
				if err := c.database.DeleteMediaKey(attachment.ID); err != nil {
					logger.Warn("media", "attachment key delete failed", "user_id", creds.UserID, "file_id", attachment.ID, "error", err)
				}
			}
			resultJSON, err := json.Marshal(map[string]any{
				"deleted": true,
				"id":      item.ID,
			})
			if err != nil {
				logger.Error("media", "attachment delete marshal failed", "user_id", creds.UserID, "error", err)
				return nil, err
			}
			logger.Success("media", "attachment deleted", "user_id", creds.UserID, "upload_id", item.ID)
			return resultJSON, nil
		}
		if !list.HasMore {
			break
		}
		next := list.NextCursor
		if next <= 0 && len(list.Items) > 0 {
			next = list.Items[len(list.Items)-1].ID
		}
		if next <= 0 || next == cursor {
			break
		}
		cursor = next
	}

	logger.Warn("media", "attachment delete failed", "user_id", creds.UserID, "reason", "file not found")
	return nil, fmt.Errorf("%w: media file not found", domain.ErrMediaNotFound)
}
