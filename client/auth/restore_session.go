package auth

import (
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *AuthClient) RestoreSession() (*LoginResult, error) {
	logger.Info("auth", "session restore started")

	creds, err := c.runtime.Session.LoadCredentials()
	if err != nil {
		logger.Error("auth", "session restore failed", "error", err)
		return nil, err
	}

	c.runtime.APIClient.SetToken(creds.Token)

	user, err := c.runtime.Session.DecodeStoredUser(creds.UserJSON)
	if err != nil {
		logger.Error("auth", "stored user decode failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("auth", "user proto marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	c.runtime.User.UpdateUser(userProto)

	logger.Success("auth", "session restored", "user_id", creds.UserID)

	return &LoginResult{
		UserProto: userProto,
	}, nil
}
