package push

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PushClient) UnregisterPushToken(token *core.CancelToken, tokenValue string) ([]byte, error) {
	logger.Info("push", "unregistering push token")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("push", "push token unregistration failed", "error", err)
		return nil, err
	}

	res, err := c.runtime.PushClient.Unregister(token.Context(), &domain.UnregisterPushTokenRequest{
		Token: tokenValue,
	})
	if err != nil {
		logger.Error("push", "push token unregistration failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	success := false
	if res != nil {
		success = res.Success
	}

	resProto, err := protocol.Marshal(mappers.MapSuccessToProto(success))
	if err != nil {
		logger.Error("push", "push token unregistration marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("push", "push token unregistered", "user_id", creds.UserID)

	return resProto, nil
}
