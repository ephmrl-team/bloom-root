package domain

const (
	LinkPreviewStatusIdle          = "idle"
	LinkPreviewStatusFetching      = "fetching"
	LinkPreviewStatusFetchingImage = "fetching_image"
	LinkPreviewStatusReady         = "ready"
	LinkPreviewStatusFailed        = "failed"
)

type LinkPreviewState struct {
	ChatID  int          `json:"chat_id"`
	URL     string       `json:"url,omitempty"`
	Status  string       `json:"status"`
	Preview *LinkPreview `json:"preview,omitempty"`
	Error   string       `json:"error,omitempty"`
}
