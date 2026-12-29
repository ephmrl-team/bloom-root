package media

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) DeleteMediaAttachmentProto(token *core.CancelToken, attachmentProto []byte) ([]byte, error) {
	var payload protocol.MediaAttachment
	if err := protocol.Unmarshal(attachmentProto, &payload); err != nil {
		return nil, err
	}
	attachment := mappers.MapProtoToMediaAttachment(&payload)
	return c.DeleteMediaAttachment(token, attachment)
}

func (c *MediaClient) DeleteMediaAttachment(token *core.CancelToken, attachment *domain.MediaAttachment) ([]byte, error) {
	logger.Info("media", "deleting attachment")

	creds, err := c.runtime.Session.GetCredentials()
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

	ctx := token.Context()
	var cursor int64
	for {
		list, err := c.runtime.MediaManager.ListFiles(ctx, 200, cursor)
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
			if err := c.runtime.MediaManager.DeleteFile(ctx, item.ID); err != nil {
				logger.Error("media", "attachment delete failed", "user_id", creds.UserID, "upload_id", item.ID, "error", err)
				return nil, err
			}
			if _, err := mediautil.DecodeMediaID(attachment.ID); err == nil {
				if err := c.runtime.Database.DeleteMediaKey(attachment.ID); err != nil {
					logger.Warn("media", "attachment key delete failed", "user_id", creds.UserID, "file_id", attachment.ID, "error", err)
				}
			}
			resultProto, err := protocol.Marshal(&protocol.DeletedMediaFile{
				Deleted: true,
				Id:      item.ID,
			})
			if err != nil {
				logger.Error("media", "attachment delete marshal failed", "user_id", creds.UserID, "error", err)
				return nil, err
			}
			logger.Success("media", "attachment deleted", "user_id", creds.UserID, "upload_id", item.ID)
			return resultProto, nil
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
