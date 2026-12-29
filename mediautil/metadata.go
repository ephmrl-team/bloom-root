package mediautil

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

func EncryptMetadata(creds *domain.SavedCredentials, contentKey string, attachment domain.MediaAttachment, fileKey []byte) (string, error) {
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
	return bloomcrypto.EncryptMediaMetadata(creds.MasterKey, creds.UserID, contentKey, plain)
}

func DecryptMetadata(creds *domain.SavedCredentials, contentKey, meta string) (*domain.MediaEnvelopeAttachment, error) {
	if creds == nil || len(creds.MasterKey) == 0 {
		return nil, domain.ErrInvalidMediaKey
	}
	plain, err := bloomcrypto.DecryptMediaMetadata(creds.MasterKey, creds.UserID, contentKey, meta)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidMediaKey, err)
	}
	defer bloomcrypto.Zero(plain)
	var attachment domain.MediaEnvelopeAttachment
	if err := json.Unmarshal(plain, &attachment); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidMediaAttachment, err)
	}
	normalized, err := NormalizeEnvelopeAttachment(attachment)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
