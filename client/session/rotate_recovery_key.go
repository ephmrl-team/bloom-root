package session

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *SessionClient) RotateRecoveryKey(token *core.CancelToken) ([]byte, error) {
	logger.Info("auth", "recovery key rotation started")

	creds, err := c.LoadCredentials()
	if err != nil {
		logger.Error("auth", "recovery key rotation credentials load failed", "error", err)
		return nil, err
	}
	defer crypto.Zero(creds.RawRecoveryKey)
	defer crypto.Zero(creds.MasterKey)
	defer crypto.Zero(creds.SecretKeys)

	userIdentity, err := mappers.ConvertCredentialsToUser(creds)
	if err != nil {
		logger.Error("auth", "recovery key rotation identity conversion failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	secretKeys, err := mappers.UnmapSecretKeys(creds.SecretKeys)
	if err != nil {
		logger.Error("auth", "recovery key rotation secret keys unpack failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer secretKeys.Wipe()

	oldRecoveryKey, oldLookupID, err := identity.NewRecoveryKey(creds.RawRecoveryKey)
	if err != nil {
		logger.Error("auth", "recovery key rotation old lookup derivation failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	crypto.Zero(oldRecoveryKey)

	newRawRecoveryKey := make([]byte, 16)
	if _, err := cryptorand.Read(newRawRecoveryKey); err != nil {
		logger.Error("auth", "recovery key generation failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer crypto.Zero(newRawRecoveryKey)

	newRecoveryKey, newLookupID, err := identity.NewRecoveryKey(newRawRecoveryKey)
	if err != nil {
		logger.Error("auth", "recovery key derivation failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	defer crypto.Zero(newRecoveryKey)

	encryptedMasterKey, err := identity.EncryptMasterKey(creds.MasterKey, newRecoveryKey, userIdentity, secretKeys)
	if err != nil {
		logger.Error("auth", "master key encryption failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	beginResponse, err := c.runtime.AuthManager.BeginRecoveryKeyRotation(token.Context())
	if err != nil {
		logger.Error("auth", "recovery key rotation begin failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if beginResponse == nil || beginResponse.Challenge == "" {
		logger.Error("auth", "recovery key rotation begin returned empty challenge", "user_id", creds.UserID)
		return nil, fmt.Errorf("recovery key rotation returned empty challenge")
	}

	_, err = c.runtime.AuthManager.RotateRecoveryKey(
		token.Context(),
		userIdentity,
		secretKeys,
		oldLookupID,
		newLookupID,
		beginResponse.Challenge,
		encryptedMasterKey,
	)
	if err != nil {
		logger.Error("auth", "recovery key rotation request failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	newRawRecoveryKeyHex := hex.EncodeToString(newRawRecoveryKey)

	c.sessionMu.Lock()
	updatedCreds, loadErr := c.loadCredentialsLocked()
	if loadErr == nil {
		if updatedCreds.UserID != creds.UserID {
			crypto.Zero(updatedCreds.RawRecoveryKey)
			crypto.Zero(updatedCreds.MasterKey)
			crypto.Zero(updatedCreds.SecretKeys)
			loadErr = fmt.Errorf("credentials user mismatch: expected %s, got %s", creds.UserID, updatedCreds.UserID)
		} else {
			crypto.Zero(updatedCreds.RawRecoveryKey)
			updatedCreds.RawRecoveryKey = append([]byte(nil), newRawRecoveryKey...)
			if saveErr := c.saveCredentialsLocked(updatedCreds); saveErr != nil {
				crypto.Zero(updatedCreds.RawRecoveryKey)
				crypto.Zero(updatedCreds.MasterKey)
				crypto.Zero(updatedCreds.SecretKeys)
				loadErr = saveErr
			}
		}
	}
	c.sessionMu.Unlock()

	if loadErr != nil {
		logger.Error("auth", "recovery key rotated but local credentials update failed", "user_id", creds.UserID, "error", loadErr)
		resultProto, marshalErr := protocol.Marshal(&protocol.RotateRecoveryKeyResult{RawRecoveryKey: newRawRecoveryKeyHex})
		if marshalErr != nil {
			logger.Error("auth", "recovery key rotation result marshal failed", "user_id", creds.UserID, "error", marshalErr)
			return nil, loadErr
		}
		return resultProto, fmt.Errorf("recovery key rotated, save the new recovery key: %w", loadErr)
	}

	resultProto, err := protocol.Marshal(&protocol.RotateRecoveryKeyResult{RawRecoveryKey: newRawRecoveryKeyHex})
	if err != nil {
		logger.Error("auth", "recovery key rotation result marshal failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	logger.Success("auth", "recovery key rotated", "user_id", creds.UserID)

	return resultProto, nil
}
