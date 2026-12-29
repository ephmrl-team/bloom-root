package crypto

import (
	"encoding/base64"
	"fmt"
)

const mediaMetadataInfo = "bloom:media:meta:v1"

func mediaMetadataAAD(userID, contentKey string) []byte {
	return []byte(mediaMetadataInfo + ":" + userID + ":" + contentKey)
}

func mediaMetadataKey(masterKey []byte, userID string) ([]byte, error) {
	return HKDF(masterKey, []byte(userID), mediaMetadataInfo, 32)
}

func EncryptMediaMetadata(masterKey []byte, userID, contentKey string, plain []byte) (string, error) {
	key, err := mediaMetadataKey(masterKey, userID)
	if err != nil {
		return "", err
	}
	defer Zero(key)
	encrypted, err := Encrypt(key, plain, mediaMetadataAAD(userID, contentKey))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

func DecryptMediaMetadata(masterKey []byte, userID, contentKey, meta string) ([]byte, error) {
	encrypted, err := base64.StdEncoding.DecodeString(meta)
	if err != nil {
		return nil, fmt.Errorf("media metadata decode failed: %w", err)
	}
	key, err := mediaMetadataKey(masterKey, userID)
	if err != nil {
		return nil, err
	}
	defer Zero(key)
	plain, err := Decrypt(key, encrypted, mediaMetadataAAD(userID, contentKey))
	if err != nil {
		return nil, fmt.Errorf("media metadata decrypt failed: %w", err)
	}
	return plain, nil
}
