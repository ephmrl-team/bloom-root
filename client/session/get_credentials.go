package session

import (
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *SessionClient) GetCredentials() (*domain.SavedCredentials, error) {
	c.credentialsMu.RLock()
	creds := c.credentials
	c.credentialsMu.RUnlock()

	if creds == nil {
		return nil, domain.ErrNotAuthenticated
	}

	return creds, nil
}
