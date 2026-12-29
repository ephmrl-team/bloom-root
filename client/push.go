package client

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) RegisterPushToken(token *CancelToken, tokenValue, environment string) ([]byte, error) {
	logger.Info("push", "registering push token")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("push", "push token registration failed", "error", err)
		return nil, err
	}

	res, err := c.pushClient.Register(token.context(), &domain.RegisterPushTokenRequest{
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

func (c *BloomClient) UnregisterPushToken(token *CancelToken, tokenValue string) ([]byte, error) {
	logger.Info("push", "unregistering push token")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("push", "push token unregistration failed", "error", err)
		return nil, err
	}

	res, err := c.pushClient.Unregister(token.context(), &domain.UnregisterPushTokenRequest{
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
