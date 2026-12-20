package client

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

const maxMediaChunkSize = 4 << 20

var mediaMimeByExtension = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".heic": "image/heic",
	".heif": "image/heif",
	".avif": "image/avif",
	".bmp":  "image/bmp",
	".tif":  "image/tiff",
	".tiff": "image/tiff",
	".mp4":  "video/mp4",
	".m4v":  "video/mp4",
	".mov":  "video/quicktime",
	".webm": "video/webm",
	".mkv":  "video/x-matroska",
	".avi":  "video/x-msvideo",
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".wav":  "audio/wav",
	".ogg":  "audio/ogg",
	".flac": "audio/flac",
	".pdf":  "application/pdf",
	".txt":  "text/plain",
	".json": "application/json",
	".zip":  "application/zip",
}

func isLowerHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for i := 0; i < len(value); i++ {
		character := value[i]
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func decodeMediaID(value string) ([]byte, error) {
	if !isLowerHex(value, 32) {
		return nil, domain.ErrInvalidMediaAttachment
	}
	decoded, err := hex.DecodeString(value)
	if err != nil {
		return nil, domain.ErrInvalidMediaAttachment
	}
	return decoded, nil
}

func decodeMediaFileKey(value string) ([]byte, error) {
	if value == "" {
		return nil, domain.ErrInvalidMediaKey
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(value)
		if err != nil {
			return nil, domain.ErrInvalidMediaKey
		}
	}
	if len(decoded) != 32 {
		return nil, domain.ErrInvalidMediaKey
	}
	return decoded, nil
}

func normalizeMediaKind(kind string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(kind))
	switch normalized {
	case domain.MediaKindImage, domain.MediaKindVideo, domain.MediaKindFile, domain.MediaKindVoice:
		return normalized, nil
	default:
		return "", domain.ErrInvalidMedia
	}
}

func mediaKindForMime(mimeType, kind string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(kind))
	if normalized != "" {
		return normalizeMediaKind(normalized)
	}
	lowerMime := strings.ToLower(strings.TrimSpace(mimeType))
	if strings.HasPrefix(lowerMime, "image/") {
		return domain.MediaKindImage, nil
	}
	if strings.HasPrefix(lowerMime, "video/") {
		return domain.MediaKindVideo, nil
	}
	if strings.HasPrefix(lowerMime, "audio/") {
		return domain.MediaKindVoice, nil
	}
	return domain.MediaKindFile, nil
}

func sanitizeMediaFilename(name string) string {
	cleaned := strings.ReplaceAll(name, "\\", "/")
	cleaned = filepath.Base(strings.TrimSpace(cleaned))
	if cleaned == "" || cleaned == "." || cleaned == ".." || cleaned == "/" {
		return "file"
	}
	runes := make([]rune, 0, len(cleaned))
	for _, value := range cleaned {
		if value < 0x20 || value == 0x7f {
			runes = append(runes, '_')
			continue
		}
		runes = append(runes, value)
	}
	if len(runes) == 0 {
		return "file"
	}
	if len(runes) > 100 {
		runes = runes[len(runes)-100:]
	}
	result := strings.TrimSpace(string(runes))
	if result == "" || result == "." || result == ".." {
		return "file"
	}
	return result
}

func mediaMimeType(path, provided string) string {
	trimmed := strings.TrimSpace(provided)
	if trimmed != "" {
		return trimmed
	}
	if value, ok := mediaMimeByExtension[strings.ToLower(filepath.Ext(path))]; ok {
		return value
	}
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		buffer := make([]byte, 512)
		read, readErr := file.Read(buffer)
		if readErr == nil || read > 0 {
			detected := http.DetectContentType(buffer[:read])
			if detected != "" {
				return detected
			}
		}
	}
	return "application/octet-stream"
}

func normalizeMediaAttachment(attachment domain.MediaAttachment) (domain.MediaAttachment, error) {
	if _, err := decodeMediaID(attachment.ID); err != nil {
		return domain.MediaAttachment{}, err
	}
	kind, err := normalizeMediaKind(attachment.Kind)
	if err != nil {
		return domain.MediaAttachment{}, err
	}
	if strings.TrimSpace(attachment.Name) == "" {
		return domain.MediaAttachment{}, domain.ErrInvalidMediaAttachment
	}
	parsedURL, err := url.Parse(attachment.FileURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return domain.MediaAttachment{}, domain.ErrInvalidMediaAttachment
	}
	if attachment.Size <= 0 || attachment.Size > domain.MaxMediaFileSize {
		return domain.MediaAttachment{}, domain.ErrMediaTooLarge
	}
	if attachment.Width < 0 || attachment.Height < 0 || attachment.DurationMs < 0 {
		return domain.MediaAttachment{}, domain.ErrInvalidMediaAttachment
	}
	chunkSize := attachment.ChunkSize
	if chunkSize == 0 {
		chunkSize = domain.MediaChunkSize
	}
	if chunkSize <= 0 || chunkSize > maxMediaChunkSize {
		return domain.MediaAttachment{}, domain.ErrInvalidMediaAttachment
	}
	expectedEncryptedSize := bloomcrypto.MediaEncryptedSize(attachment.Size, chunkSize)
	if expectedEncryptedSize <= 0 || expectedEncryptedSize > domain.MaxMediaBlobSize {
		return domain.MediaAttachment{}, domain.ErrMediaTooLarge
	}
	if attachment.EncryptedSize == 0 {
		attachment.EncryptedSize = expectedEncryptedSize
	} else if attachment.EncryptedSize != expectedEncryptedSize {
		return domain.MediaAttachment{}, domain.ErrInvalidMediaAttachment
	}
	if attachment.Thumbhash != "" {
		normalized, err := thumbhashNormalize(attachment.Thumbhash)
		if err != nil {
			return domain.MediaAttachment{}, fmt.Errorf("%w: %v", domain.ErrMediaThumbhash, err)
		}
		attachment.Thumbhash = normalized
	}
	attachment.Kind = kind
	attachment.Name = sanitizeMediaFilename(attachment.Name)
	attachment.MimeType = strings.TrimSpace(attachment.MimeType)
	attachment.ChunkSize = chunkSize
	return attachment, nil
}

func normalizeMediaEnvelopeAttachment(attachment domain.MediaEnvelopeAttachment) (domain.MediaEnvelopeAttachment, error) {
	normalized, err := normalizeMediaAttachment(attachment.MediaAttachment)
	if err != nil {
		return domain.MediaEnvelopeAttachment{}, err
	}
	fileKey, err := decodeMediaFileKey(attachment.FileKey)
	if err != nil {
		return domain.MediaEnvelopeAttachment{}, err
	}
	return domain.MediaEnvelopeAttachment{
		MediaAttachment: normalized,
		FileKey:         base64.StdEncoding.EncodeToString(fileKey),
	}, nil
}
