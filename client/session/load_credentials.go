package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *SessionClient) LoadCredentials() (*domain.SavedCredentials, error) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	return c.loadCredentialsLocked()
}

func (c *SessionClient) LoadMediaCredentials() (*domain.SavedCredentials, error) {
	creds, err := c.LoadCredentials()
	if err != nil {
		return nil, err
	}
	if creds == nil || len(creds.MasterKey) == 0 {
		if creds != nil {
			crypto.Zero(creds.MasterKey)
		}
		return nil, domain.ErrInvalidMediaKey
	}
	return creds, nil
}

func (c *SessionClient) loadCredentialsLocked() (*domain.SavedCredentials, error) {
	filePath := filepath.Join(c.runtime.StoragePath, "session.dat")

	ciphertext, err := os.ReadFile(filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			logger.Error("credentials", "session file read failed", "error", err)
		}
		return nil, err
	}

	if len(c.runtime.EncryptionKey) != 32 {
		logger.Error("credentials", "invalid encryption key")
		return nil, errors.New("invalid encryption key")
	}

	plainText, err := crypto.Decrypt(c.runtime.EncryptionKey, ciphertext, nil)
	if err != nil {
		logger.Error("credentials", "credentials decryption failed", "error", err)
		return nil, err
	}
	defer crypto.Zero(plainText)

	var creds domain.SavedCredentials
	err = json.Unmarshal(plainText, &creds)
	if err != nil {
		logger.Error("credentials", "credentials unmarshal failed", "error", err)
		return nil, err
	}

	if _, err := mappers.ConvertCredentialsToUser(&creds); err != nil {
		logger.Error("credentials", "credentials validation failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	publicCreds := copyPublicCredentials(&creds)

	c.credentialsMu.Lock()
	c.credentials = publicCreds
	c.credentialsMu.Unlock()

	logger.Success("credentials", "credentials loaded", "user_id", creds.UserID)

	return &creds, nil
}
