package domain

import "time"

const (
	MaxMediaFileSize      int64 = 25 << 20
	MaxMediaBlobSize      int64 = 25<<20 + 64<<10
	MediaChunkSize              = 1 << 20
	MaxMediaEnvelopeSize        = 60 * 1024
	MaxMediaThumbnailSize       = 4 << 20
	MediaEnvelopeType           = "bloom.media"
	MediaEnvelopeVersion        = 1
	MediaKindImage              = "image"
	MediaKindVideo              = "video"
	MediaKindFile               = "file"
	MediaKindVoice              = "voice"
)

type MediaAttachment struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"`
	Name          string  `json:"name"`
	MimeType      string  `json:"mime_type"`
	Size          int64   `json:"size"`
	Width         int     `json:"width,omitempty"`
	Height        int     `json:"height,omitempty"`
	DurationMs    int64   `json:"duration_ms,omitempty"`
	Thumbhash     string  `json:"thumbhash,omitempty"`
	Waveform      []uint8 `json:"waveform,omitempty"`
	FileURL       string  `json:"file_url"`
	EncryptedSize int64   `json:"encrypted_size"`
	ChunkSize     int     `json:"chunk_size"`
}

type MediaEnvelopeAttachment struct {
	MediaAttachment
	FileKey string `json:"file_key"`
}

type MediaEnvelopePreview struct {
	URL         string                   `json:"url"`
	Title       string                   `json:"title,omitempty"`
	Description string                   `json:"description,omitempty"`
	SiteName    string                   `json:"site_name,omitempty"`
	Image       *MediaEnvelopeAttachment `json:"image,omitempty"`
}

type MediaEnvelope struct {
	Type        string                    `json:"type"`
	Version     int                       `json:"v"`
	Text        string                    `json:"text,omitempty"`
	Attachments []MediaEnvelopeAttachment `json:"attachments"`
	Preview     *MediaEnvelopePreview     `json:"preview,omitempty"`
}

type LinkPreview struct {
	URL         string           `json:"url"`
	Title       string           `json:"title,omitempty"`
	Description string           `json:"description,omitempty"`
	SiteName    string           `json:"site_name,omitempty"`
	Image       *MediaAttachment `json:"image,omitempty"`
}

type MediaUploadInput struct {
	Path          string  `json:"path"`
	Name          string  `json:"name,omitempty"`
	MimeType      string  `json:"mime_type,omitempty"`
	Kind          string  `json:"kind,omitempty"`
	Width         int     `json:"width,omitempty"`
	Height        int     `json:"height,omitempty"`
	DurationMs    int64   `json:"duration_ms,omitempty"`
	Thumbhash     string  `json:"thumbhash,omitempty"`
	ThumbnailData string  `json:"thumbnail_data,omitempty"`
	Waveform      []uint8 `json:"waveform,omitempty"`
}

type MediaDownloadResult struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	Cached bool   `json:"cached"`
}

type PresignMediaRequest struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
}

type MediaUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type PresignMediaResponse struct {
	Key     string       `json:"key"`
	FileURL string       `json:"file_url"`
	Size    int64        `json:"size"`
	Upload  *MediaUpload `json:"upload,omitempty"`
}

type ConfirmMediaRequest struct {
	Key  string `json:"key"`
	Meta string `json:"meta,omitempty"`
}

type ConfirmMediaResponse struct {
	Key          string `json:"key"`
	FileURL      string `json:"file_url"`
	Size         int64  `json:"size"`
	ChargedBytes int64  `json:"charged_bytes"`
	UploadID     int64  `json:"upload_id"`
}

type MediaUploadResult struct {
	Attachment *MediaAttachment
	UploadID   int64
	ContentKey string
}

type MediaQuotaPeriod struct {
	Limit     int64 `json:"limit"`
	Used      int64 `json:"used"`
	Reserved  int64 `json:"reserved"`
	Remaining int64 `json:"remaining"`
}

type MediaQuota struct {
	Total       MediaQuotaPeriod `json:"total"`
	Pending     int              `json:"pending"`
	MaxFileSize int64            `json:"max_file_size"`
	MaxBlobSize int64            `json:"max_blob_size"`
	MaxPending  int              `json:"max_pending"`
}

type MediaFile struct {
	ID          int64            `json:"id"`
	Key         string           `json:"key,omitempty"`
	FileURL     string           `json:"file_url"`
	Size        int64            `json:"size"`
	Meta        string           `json:"meta,omitempty"`
	Attachment  *MediaAttachment `json:"attachment,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	ConfirmedAt *time.Time       `json:"confirmed_at,omitempty"`
}

type MediaFileList struct {
	Items      []MediaFile `json:"items"`
	NextCursor int64       `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}
