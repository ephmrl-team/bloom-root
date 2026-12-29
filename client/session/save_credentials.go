package session

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *SessionClient) SaveCredentials(creds *domain.SavedCredentials) error {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	return c.saveCredentialsLocked(creds)
}

func (c *SessionClient) saveCredentialsLocked(creds *domain.SavedCredentials) error {
	if creds == nil {
		logger.Error("credentials", "credentials are nil")
		return errors.New("credentials are nil")
	}

	if _, err := mappers.ConvertCredentialsToUser(creds); err != nil {
		logger.Error("credentials", "credentials validation failed", "user_id", creds.UserID, "error", err)
		return err
	}

	plainText, err := json.Marshal(creds)
	if err != nil {
		logger.Error("credentials", "credentials marshal failed", "user_id", creds.UserID, "error", err)
		return err
	}
	defer crypto.Zero(plainText)

	if len(c.runtime.EncryptionKey) != 32 {
		logger.Error("credentials", "invalid encryption key", "user_id", creds.UserID)
		return errors.New("invalid encryption key")
	}

	ciphertext, err := crypto.Encrypt(c.runtime.EncryptionKey, plainText, nil)
	if err != nil {
		logger.Error("credentials", "credentials encryption failed", "user_id", creds.UserID, "error", err)
		return err
	}

	filePath := filepath.Join(c.runtime.StoragePath, "session.dat")
	if err := writeFileAtomic(filePath, ciphertext); err != nil {
		logger.Error("credentials", "session file write failed", "user_id", creds.UserID, "error", err)
		return err
	}

	crypto.Zero(creds.RawRecoveryKey)
	crypto.Zero(creds.MasterKey)
	crypto.Zero(creds.SecretKeys)

	publicCreds := copyPublicCredentials(creds)

	c.credentialsMu.Lock()
	c.credentials = publicCreds
	c.credentialsMu.Unlock()

	logger.Success("credentials", "credentials saved", "user_id", creds.UserID)

	return nil
}
