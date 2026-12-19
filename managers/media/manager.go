package media

import (
	"github.com/ephmrl-team/bloom-root/api/media"
)

type MediaManager struct {
	mediaClient *media.MediaClient
}

func NewMediaManager(mediaClient *media.MediaClient) *MediaManager {
	return &MediaManager{
		mediaClient: mediaClient,
	}
}
