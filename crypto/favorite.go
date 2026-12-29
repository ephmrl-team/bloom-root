package crypto

import (
	"encoding/base64"
	"errors"
)

const (
	favoriteKeyInfo     = "bloom:favorite:key:v1"
	favoritePayloadInfo = "bloom:favorite:payload:v1"

	FavoriteKeySize           = 32
	FavoriteKeyCiphertextSize = 48
	FavoriteSaltSize          = 32
	FavoriteNonceSize         = 12
	FavoriteTagSize           = 16
)

func WrapFavoriteKey(masterKey []byte, userID, favoriteID string, favoriteKey []byte) (string, string, error) {
	if len(favoriteKey) != FavoriteKeySize {
		return "", "", errors.New("invalid favorite key size")
	}
	kek, err := HKDF(masterKey, []byte(userID), favoriteKeyInfo, FavoriteKeySize)
	if err != nil {
		return "", "", err
	}
	defer Zero(kek)

	aad := []byte(favoriteKeyInfo + ":" + userID + ":" + favoriteID)
	full, err := Encrypt(kek, favoriteKey, aad)
	if err != nil {
		return "", "", err
	}
	defer Zero(full)
	if len(full) != FavoriteNonceSize+FavoriteKeyCiphertextSize {
		return "", "", errors.New("invalid wrapped favorite key size")
	}
	return base64.StdEncoding.EncodeToString(full[FavoriteNonceSize:]), base64.StdEncoding.EncodeToString(full[:FavoriteNonceSize]), nil
}

func UnwrapFavoriteKey(masterKey []byte, userID, favoriteID, keyCiphertext, keyNonce string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(keyCiphertext)
	if err != nil {
		return nil, errors.New("invalid favorite key ciphertext")
	}
	nonce, err := base64.StdEncoding.DecodeString(keyNonce)
	if err != nil {
		return nil, errors.New("invalid favorite key nonce")
	}
	if len(ciphertext) != FavoriteKeyCiphertextSize || len(nonce) != FavoriteNonceSize {
		return nil, errors.New("invalid wrapped favorite key")
	}

	full := make([]byte, 0, len(nonce)+len(ciphertext))
	full = append(full, nonce...)
	full = append(full, ciphertext...)
	defer Zero(full)

	kek, err := HKDF(masterKey, []byte(userID), favoriteKeyInfo, FavoriteKeySize)
	if err != nil {
		return nil, err
	}
	defer Zero(kek)

	aad := []byte(favoriteKeyInfo + ":" + userID + ":" + favoriteID)
	favoriteKey, err := Decrypt(kek, full, aad)
	if err != nil {
		return nil, errors.New("failed to unwrap favorite key")
	}
	if len(favoriteKey) != FavoriteKeySize {
		Zero(favoriteKey)
		return nil, errors.New("invalid favorite key size")
	}
	return favoriteKey, nil
}

func EncryptFavoritePayload(favoriteKey, salt []byte, userID, favoriteID string, plaintext []byte) (string, string, error) {
	if len(favoriteKey) != FavoriteKeySize {
		return "", "", errors.New("invalid favorite key size")
	}
	if len(salt) != FavoriteSaltSize {
		return "", "", errors.New("invalid favorite salt size")
	}
	payloadKey, err := HKDF(favoriteKey, salt, favoritePayloadInfo, FavoriteKeySize)
	if err != nil {
		return "", "", err
	}
	defer Zero(payloadKey)

	aad := []byte(favoritePayloadInfo + ":" + userID + ":" + favoriteID)
	full, err := Encrypt(payloadKey, plaintext, aad)
	if err != nil {
		return "", "", err
	}
	defer Zero(full)
	if len(full) < FavoriteNonceSize+FavoriteTagSize {
		return "", "", errors.New("invalid favorite payload ciphertext")
	}
	return base64.StdEncoding.EncodeToString(full[FavoriteNonceSize:]), base64.StdEncoding.EncodeToString(full[:FavoriteNonceSize]), nil
}

func DecryptFavoritePayload(favoriteKey, salt []byte, userID, favoriteID, ciphertext, nonce string) ([]byte, error) {
	if len(favoriteKey) != FavoriteKeySize {
		return nil, errors.New("invalid favorite key size")
	}
	if len(salt) != FavoriteSaltSize {
		return nil, errors.New("invalid favorite salt size")
	}
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, errors.New("invalid favorite payload ciphertext")
	}
	nonceBytes, err := base64.StdEncoding.DecodeString(nonce)
	if err != nil {
		return nil, errors.New("invalid favorite payload nonce")
	}
	if len(nonceBytes) != FavoriteNonceSize || len(ciphertextBytes) < FavoriteTagSize {
		return nil, errors.New("invalid favorite payload")
	}

	full := make([]byte, 0, len(nonceBytes)+len(ciphertextBytes))
	full = append(full, nonceBytes...)
	full = append(full, ciphertextBytes...)
	defer Zero(full)

	payloadKey, err := HKDF(favoriteKey, salt, favoritePayloadInfo, FavoriteKeySize)
	if err != nil {
		return nil, err
	}
	defer Zero(payloadKey)

	aad := []byte(favoritePayloadInfo + ":" + userID + ":" + favoriteID)
	plaintext, err := Decrypt(payloadKey, full, aad)
	if err != nil {
		return nil, errors.New("failed to decrypt favorite payload")
	}
	return plaintext, nil
}
