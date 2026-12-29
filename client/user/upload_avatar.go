package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	thumbhashlib "github.com/ephmrl-team/bloom-root/thumbhash"
)

func (c *UserClient) UploadAvatar(token *core.CancelToken, data []byte, contentType string) ([]byte, error) {
	return c.uploadAvatar(token, data, contentType, "")
}

func (c *UserClient) UploadAvatarWithThumbhash(token *core.CancelToken, data []byte, contentType, thumbhash string) ([]byte, error) {
	return c.uploadAvatar(token, data, contentType, thumbhash)
}

func (c *UserClient) uploadAvatar(token *core.CancelToken, data []byte, contentType, thumbhash string) ([]byte, error) {
	logger.Info("user", "uploading avatar", "size", len(data))

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "avatar upload failed", "error", err)
		return nil, err
	}

	if len(data) == 0 {
		logger.Error("user", "avatar upload failed", "user_id", creds.UserID, "reason", "avatar is empty")
		return nil, domain.ErrEmptyAvatar
	}

	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	var thumbhashPtr *string
	if strings.TrimSpace(thumbhash) != "" {
		normalized, err := thumbhashlib.Normalize(thumbhash)
		if err != nil {
			logger.Error("user", "avatar thumbhash invalid", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrAvatarThumbhash, err)
		}
		thumbhashPtr = &normalized
	} else if encoded, _, _, err := thumbhashlib.EncodeBytes(data); err == nil {
		thumbhashPtr = &encoded
	} else {
		logger.Warn("user", "avatar thumbhash skipped", "user_id", creds.UserID, "error", err)
	}

	upload, err := c.runtime.UserManager.PresignAvatar(token.Context(), contentType)
	if err != nil {
		logger.Error("user", "avatar presign failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if upload == nil || upload.URL == "" || upload.Key == "" {
		logger.Error("user", "avatar presign failed", "user_id", creds.UserID, "reason", "invalid upload response")
		return nil, domain.ErrInvalidAvatarUpload
	}

	if err := c.runtime.UserManager.UploadAvatar(token.Context(), upload, data); err != nil {
		logger.Error("user", "avatar upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	user, err := c.runtime.UserManager.ConfirmAvatarWithThumbhash(token.Context(), upload.Key, thumbhashPtr)
	if err != nil {
		logger.Error("user", "avatar confirm failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "avatar user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: avatar user ID mismatch", domain.ErrIdentityMismatch)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "avatar user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify avatar user: %w", err)
	}

	err = c.runtime.Database.SaveUser(user)
	if err != nil {
		logger.Error("user", "avatar user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	_ = c.runtime.Session.UpdateCredentialsUserJSON(userBytes)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.UpdateUser(userProto)

	logger.Success("user", "avatar uploaded", "user_id", user.ID)

	return userProto, nil
}
