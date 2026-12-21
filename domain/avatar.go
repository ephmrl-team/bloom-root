package domain

import "time"

type PresignAvatarRequest struct {
	ContentType string `json:"content_type"`
}

type ConfirmAvatarRequest struct {
	Key       string  `json:"key"`
	Thumbhash *string `json:"thumbhash,omitempty"`
}

type PresignedUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Key       string            `json:"key"`
	ExpiresAt time.Time         `json:"expires_at"`
}
