package push

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PushClient) RegisterPushToken(token *core.CancelToken, tokenValue, environment string) ([]byte, error) {
	logger.Info("push", "registering push token")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("push", "push token registration failed", "error", err)
		return nil, err
	}

	res, err := c.runtime.PushClient.Register(token.Context(), &domain.RegisterPushTokenRequest{
		Token:       tokenValue,
		Platform:    "ios",
		Environment: environment,
	})
	if err != nil {
		logger.Error("push", "push token registration failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	success := false
	if res != nil {
		success = res.Success
	}

	resProto, err := protocol.Marshal(mappers.MapSuccessToProto(success))
	if err != nil {
		logger.Error("push", "push token registration marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("push", "push token registered", "user_id", creds.UserID)

	return resProto, nil
}
