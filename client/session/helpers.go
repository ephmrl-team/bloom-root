package session

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ephmrl-team/bloom-root/domain"
)

func decodeStoredUser(userJSON []byte) (*domain.User, error) {
	var user domain.User
	if err := json.Unmarshal(userJSON, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *SessionClient) DecodeStoredUser(userJSON []byte) (*domain.User, error) {
	return decodeStoredUser(userJSON)
}

func copyPublicCredentials(creds *domain.SavedCredentials) *domain.SavedCredentials {
	if creds == nil {
		return nil
	}

	return &domain.SavedCredentials{
		UserID: creds.UserID,
		PublicKeys: domain.PublicKeys{
			MlKem768: creds.PublicKeys.MlKem768,
			X448:     creds.PublicKeys.X448,
			Ed448:    creds.PublicKeys.Ed448,
		},
		UserJSON: append([]byte(nil), creds.UserJSON...),
		Token:    creds.Token,
	}
}

func writeFileAtomic(filePath string, data []byte) error {
	dir := filepath.Dir(filePath)
	tmpFile, err := os.CreateTemp(dir, ".session-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		return err
	}

	cleanup = false
	return nil
}
