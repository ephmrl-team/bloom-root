package media

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) ListMediaFiles(token *core.CancelToken, limit int, beforeID int64) ([]byte, error) {
	logger.Info("media", "listing files", "limit", limit, "before_id", beforeID)

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("media", "file list failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	list, err := c.runtime.MediaManager.ListFiles(token.Context(), limit, beforeID)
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
	keys := make(map[string]string)
	for i := range list.Items {
		item := &list.Items[i]
		contentKey := item.Key
		meta := item.Meta
		item.Key = ""
		item.Meta = ""
		if contentKey == "" || meta == "" {
			continue
		}
		attachment, decryptErr := mediautil.DecryptMetadata(creds, contentKey, meta)
		if decryptErr != nil {
			logger.Warn("media", "file metadata decrypt failed", "user_id", creds.UserID, "upload_id", item.ID, "error", decryptErr)
			continue
		}
		keys[attachment.ID] = attachment.FileKey
		public := attachment.MediaAttachment
		item.Attachment = &public
	}
	c.saveMediaKeys(keys)

	listProto, err := protocol.Marshal(mappers.MapMediaFileListToProto(list))
	if err != nil {
		logger.Error("media", "file list marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "files listed", "user_id", creds.UserID, "count", len(list.Items), "has_more", list.HasMore)

	return listProto, nil
}
