package media

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) DeleteMediaFile(token *core.CancelToken, uploadID int64) ([]byte, error) {
	logger.Info("media", "deleting file", "upload_id", uploadID)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("media", "file delete failed", "error", err)
		return nil, err
	}
	if uploadID <= 0 {
		logger.Error("media", "file delete failed", "user_id", creds.UserID, "reason", "invalid upload id")
		return nil, domain.ErrInvalidMedia
	}

	if err := c.runtime.MediaManager.DeleteFile(token.Context(), uploadID); err != nil {
		logger.Error("media", "file delete failed", "user_id", creds.UserID, "upload_id", uploadID, "error", err)
		return nil, err
	}

	resultProto, err := protocol.Marshal(&protocol.DeletedMediaFile{
		Deleted: true,
		Id:      uploadID,
	})
	if err != nil {
		logger.Error("media", "file delete marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "file deleted", "user_id", creds.UserID, "upload_id", uploadID)

	return resultProto, nil
}
