package mediautil

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

const wallpaperPayloadInfo = "bloom:wallpaper:payload:v1"

func wallpaperAAD(chatID int, scope, userID string) []byte {
	if scope == domain.WallpaperScopeLocal {
		return []byte(wallpaperPayloadInfo + ":local:" + userID + ":" + strconv.Itoa(chatID))
	}
	return []byte(wallpaperPayloadInfo + ":shared:" + strconv.Itoa(chatID))
}

func EncryptWallpaper(key []byte, chatID int, scope, userID string, attachment domain.MediaEnvelopeAttachment) (string, error) {
	if len(key) != 32 {
		return "", domain.ErrInvalidMediaKey
	}
	normalized, err := NormalizeEnvelopeAttachment(attachment)
	if err != nil {
		return "", err
	}
	plain, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	defer crypto.Zero(plain)
	full, err := crypto.Encrypt(key, plain, wallpaperAAD(chatID, scope, userID))
	if err != nil {
		return "", err
	}
	defer crypto.Zero(full)
	return base64.StdEncoding.EncodeToString(full), nil
}

func DecryptWallpaper(key []byte, chatID int, scope, userID, payload string) (*domain.MediaEnvelopeAttachment, error) {
	if len(key) != 32 {
		return nil, domain.ErrInvalidMediaKey
	}
	full, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return nil, domain.ErrInvalidMediaAttachment
	}
	defer crypto.Zero(full)
	plain, err := crypto.Decrypt(key, full, wallpaperAAD(chatID, scope, userID))
	if err != nil {
		return nil, domain.ErrInvalidMediaKey
	}
	defer crypto.Zero(plain)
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
