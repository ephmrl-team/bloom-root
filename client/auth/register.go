package auth

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

type RegisterResult struct {
	UserProto      []byte
	RawRecoveryKey string
}

func (c *AuthClient) Register(token *core.CancelToken) (*RegisterResult, error) {
	logger.Info("auth", "registration started")

	userIdentity, secret, rawRecoveryKey, recoveryKey, masterKey, lookupID, err := identity.GenerateIdentity()
	if err != nil {
		logger.Error("auth", "identity generation failed", "error", err)
		return nil, err
	}
	defer secret.Wipe()

	registerResponse, err := c.runtime.AuthManager.Register(token.Context(), userIdentity, secret, masterKey, recoveryKey, lookupID)
	if err != nil {
		logger.Error("auth", "registration request failed", "error", err)
		return nil, err
	}

	if err := mappers.VerifyIdentity(userIdentity.ID, &userIdentity.PublicKeys); err != nil {
		logger.Error("auth", "identity verification failed", "user_id", userIdentity.ID, "error", err)
		return nil, err
	}
	if registerResponse.User.ID != userIdentity.ID {
		err := fmt.Errorf("%w: register response user ID mismatch", domain.ErrIdentityMismatch)
		logger.Error("auth", "registered user mismatch", "expected_user_id", userIdentity.ID, "actual_user_id", registerResponse.User.ID, "error", err)
		return nil, err
	}
	if _, err := mappers.ConvertUserToIdentity(&registerResponse.User); err != nil {
		logger.Error("auth", "registered user verification failed", "user_id", registerResponse.User.ID, "error", err)
		return nil, fmt.Errorf("failed to verify registered user: %w", err)
	}

	mappedSecretKeys, err := mappers.MapSecretKeys(secret)
	if err != nil {
		logger.Error("auth", "secret keys mapping failed", "user_id", registerResponse.User.ID, "error", err)
		return nil, err
	}

	userBytes, err := json.Marshal(registerResponse.User)
	if err != nil {
		logger.Error("auth", "user marshal failed", "user_id", registerResponse.User.ID, "error", err)
		return nil, err
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(&registerResponse.User))
	if err != nil {
		logger.Error("auth", "user proto marshal failed", "user_id", registerResponse.User.ID, "error", err)
		return nil, err
	}

	rawRecoveryKeyHex := hex.EncodeToString(rawRecoveryKey)

	err = c.runtime.Session.SaveCredentials(&domain.SavedCredentials{
		UserID:         registerResponse.User.ID,
		RawRecoveryKey: rawRecoveryKey,
		MasterKey:      masterKey,
		PublicKeys: *mappers.MapPublicKeys(
			userIdentity.PublicKeys.MlKem768,
			userIdentity.PublicKeys.X448,
			userIdentity.PublicKeys.Ed448,
		),
		SecretKeys: *mappedSecretKeys,
		UserJSON:   userBytes,
		Token:      registerResponse.Token,
	})
	if err != nil {
		logger.Error("auth", "credentials save failed", "user_id", registerResponse.User.ID, "error", err)
		return nil, err
	}

	if err := c.runtime.Database.SaveUser(&registerResponse.User); err != nil {
		logger.Error("auth", "user save failed", "user_id", registerResponse.User.ID, "error", err)
	}

	c.runtime.APIClient.SetToken(registerResponse.Token)
	c.runtime.WebSocket.StartWebSocket(context.Background(), c.runtime.WSURL)

	c.runtime.User.UpdateUser(userProto)

	logger.Success("auth", "registration completed", "user_id", registerResponse.User.ID)

	return &RegisterResult{
		UserProto:      userProto,
		RawRecoveryKey: rawRecoveryKeyHex,
	}, nil
}
