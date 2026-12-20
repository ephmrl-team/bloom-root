package client

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

const mediaMetadataInfo = "bloom:media:meta:v1"

func mediaMetadataAAD(userID, contentKey string) []byte {
	return []byte(mediaMetadataInfo + ":" + userID + ":" + contentKey)
}

func mediaMetadataKey(masterKey []byte, userID string) ([]byte, error) {
	return bloomcrypto.HKDF(masterKey, []byte(userID), mediaMetadataInfo, 32)
}

func (c *BloomClient) loadMediaCredentials() (*domain.SavedCredentials, error) {
	creds, err := c.loadCredentials()
	if err != nil {
		return nil, err
	}
	if creds == nil || len(creds.MasterKey) == 0 {
		if creds != nil {
			bloomcrypto.Zero(creds.MasterKey)
		}
		return nil, domain.ErrInvalidMediaKey
	}
	return creds, nil
}

func (c *BloomClient) encryptMediaMetadata(creds *domain.SavedCredentials, contentKey string, attachment domain.MediaAttachment, fileKey []byte) (string, error) {
	if creds == nil || len(creds.MasterKey) == 0 {
		return "", domain.ErrInvalidMediaKey
	}
	envelopeAttachment := domain.MediaEnvelopeAttachment{
		MediaAttachment: attachment,
		FileKey:         base64.StdEncoding.EncodeToString(fileKey),
	}
	plain, err := json.Marshal(envelopeAttachment)
	if err != nil {
		return "", err
	}
	key, err := mediaMetadataKey(creds.MasterKey, creds.UserID)
	if err != nil {
		return "", err
	}
	defer bloomcrypto.Zero(key)
	encrypted, err := bloomcrypto.Encrypt(key, plain, mediaMetadataAAD(creds.UserID, contentKey))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func (c *BloomClient) decryptMediaMetadata(creds *domain.SavedCredentials, contentKey string, meta string) (*domain.MediaEnvelopeAttachment, error) {
	if creds == nil || len(creds.MasterKey) == 0 {
		return nil, domain.ErrInvalidMediaKey
	}
	encrypted, err := base64.StdEncoding.DecodeString(meta)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidMediaKey, err)
	}
	key, err := mediaMetadataKey(creds.MasterKey, creds.UserID)
	if err != nil {
		return nil, err
	}
	defer bloomcrypto.Zero(key)
	plain, err := bloomcrypto.Decrypt(key, encrypted, mediaMetadataAAD(creds.UserID, contentKey))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidMediaKey, err)
	}
	var attachment domain.MediaEnvelopeAttachment
	if err := json.Unmarshal(plain, &attachment); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidMediaAttachment, err)
	}
	normalized, err := normalizeMediaEnvelopeAttachment(attachment)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
