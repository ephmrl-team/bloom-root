package media

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MediaClient) GetMediaQuota(token *core.CancelToken) ([]byte, error) {
	logger.Info("media", "loading quota")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("media", "quota load failed", "error", err)
		return nil, err
	}

	quota, err := c.runtime.MediaManager.Quota(token.Context())
	if err != nil {
		logger.Error("media", "quota load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if quota == nil {
		logger.Error("media", "quota load failed", "user_id", creds.UserID, "reason", "empty quota response")
		return nil, domain.ErrInvalidMedia
	}

	quotaProto, err := protocol.Marshal(mappers.MapMediaQuotaToProto(quota))
	if err != nil {
		logger.Error("media", "quota marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("media", "quota loaded", "user_id", creds.UserID, "used", quota.Total.Used, "remaining", quota.Total.Remaining)

	return quotaProto, nil
}
