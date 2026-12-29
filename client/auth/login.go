package auth

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

type LoginResult struct {
	UserProto []byte
}

func (c *AuthClient) Login(token *core.CancelToken, rawRecoveryKey string) (*LoginResult, error) {
	logger.Info("auth", "login started")

	rawRecoveryKeyBytes, err := hex.DecodeString(rawRecoveryKey)
	if err != nil {
		logger.Error("auth", "recovery key decode failed", "error", err)
		return nil, err
	}

	recoveryKeyBytes, lookupID, err := identity.NewRecoveryKey(rawRecoveryKeyBytes)
	if err != nil {
		logger.Error("auth", "recovery key parse failed", "error", err)
		return nil, err
	}
	defer crypto.Zero(recoveryKeyBytes)

	beginLoginResponse, err := c.runtime.AuthManager.BeginLogin(token.Context(), lookupID)
	if err != nil {
		logger.Error("auth", "login begin failed", "error", err)
		return nil, err
	}

	userIdentity, err := mappers.ConvertPublicKeysToUser(beginLoginResponse.UserID, &domain.PublicKeys{
		MlKem768: beginLoginResponse.Keys.IdentityKeys.IdentityPublicKeys.MlKemPublicKey,
		X448:     beginLoginResponse.Keys.IdentityKeys.IdentityPublicKeys.EcdhPublicKey,
		Ed448:    beginLoginResponse.Keys.IdentityKeys.IdentityPublicKeys.EdPublicKey,
	})
	if err != nil {
		logger.Error("auth", "login identity conversion failed", "user_id", beginLoginResponse.UserID, "error", err)
		return nil, err
	}

	finishLoginResult, masterKey, secretKeys, err := c.runtime.AuthManager.FinishLogin(token.Context(), beginLoginResponse, userIdentity, recoveryKeyBytes)
	if err != nil {
		logger.Error("auth", "login finish failed", "user_id", beginLoginResponse.UserID, "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	if finishLoginResult.User.ID != userIdentity.ID {
		err := fmt.Errorf("%w: login response user ID mismatch", domain.ErrIdentityMismatch)
		logger.Error("auth", "logged in user mismatch", "expected_user_id", userIdentity.ID, "actual_user_id", finishLoginResult.User.ID, "error", err)
		return nil, err
	}
	if _, err := mappers.ConvertUserToIdentity(&finishLoginResult.User); err != nil {
		logger.Error("auth", "logged in user verification failed", "user_id", finishLoginResult.User.ID, "error", err)
		return nil, fmt.Errorf("failed to verify logged in user: %w", err)
	}

	userBytes, err := json.Marshal(finishLoginResult.User)
	if err != nil {
		logger.Error("auth", "user marshal failed", "user_id", finishLoginResult.User.ID, "error", err)
		return nil, err
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(&finishLoginResult.User))
	if err != nil {
		logger.Error("auth", "user proto marshal failed", "user_id", finishLoginResult.User.ID, "error", err)
		return nil, err
	}

	mappedSecretKeys, err := mappers.MapSecretKeys(secretKeys)
	if err != nil {
		logger.Error("auth", "secret keys mapping failed", "user_id", finishLoginResult.User.ID, "error", err)
		return nil, err
	}

	err = c.runtime.Session.SaveCredentials(&domain.SavedCredentials{
		UserID:         finishLoginResult.User.ID,
		RawRecoveryKey: rawRecoveryKeyBytes,
		MasterKey:      masterKey,
		PublicKeys: *mappers.MapPublicKeys(
			userIdentity.PublicKeys.MlKem768,
			userIdentity.PublicKeys.X448,
			userIdentity.PublicKeys.Ed448,
		),
		SecretKeys: *mappedSecretKeys,
		UserJSON:   userBytes,
		Token:      finishLoginResult.Token,
	})
	if err != nil {
		logger.Error("auth", "credentials save failed", "user_id", finishLoginResult.User.ID, "error", err)
		return nil, err
	}

	if err := c.runtime.Database.SaveUser(&finishLoginResult.User); err != nil {
		logger.Error("auth", "user save failed", "user_id", finishLoginResult.User.ID, "error", err)
	}

	c.runtime.APIClient.SetToken(finishLoginResult.Token)
	c.runtime.WebSocket.StartWebSocket(context.Background(), c.runtime.WSURL)

	c.runtime.User.UpdateUser(userProto)

	logger.Success("auth", "login completed", "user_id", finishLoginResult.User.ID)

	return &LoginResult{
		UserProto: userProto,
	}, nil
}
