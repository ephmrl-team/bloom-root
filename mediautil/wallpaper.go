package mediautil

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

const wallpaperPayloadInfo = "bloom:wallpaper:payload:v1"

func wallpaperAAD(chatID int, scope, userID string) []byte {
	switch scope {
	case domain.WallpaperScopeLocal:
		return []byte(wallpaperPayloadInfo + ":local:" + userID + ":" + strconv.Itoa(chatID))
	case domain.WallpaperScopeGlobal:
		return []byte(wallpaperPayloadInfo + ":global:" + userID)
	default:
		return []byte(wallpaperPayloadInfo + ":shared:" + strconv.Itoa(chatID))
	}
}

func WriteWallpaperTemp(root string, data []byte) (string, error) {
	if root == "" {
		root = os.TempDir()
	}
	dir := filepath.Join(root, "media-tmp")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "wallpaper-*.tmp")
	if err != nil {
		return "", err
	}
	path := file.Name()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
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
