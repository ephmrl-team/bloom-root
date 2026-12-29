package preview

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
)

const linkPreviewDebounce = 300 * time.Millisecond

type linkPreviewEntry struct {
	URL        string
	Status     string
	Preview    *domain.MediaEnvelopePreview
	Error      string
	generation uint64
	cancel     context.CancelFunc
}

func linkPreviewStateFromEntry(chatID int, entry *linkPreviewEntry) *domain.LinkPreviewState {
	state := &domain.LinkPreviewState{
		ChatID: chatID,
		URL:    entry.URL,
		Status: entry.Status,
		Error:  entry.Error,
	}
	if entry.Preview != nil {
		preview := &domain.LinkPreview{
			URL:         entry.Preview.URL,
			Title:       entry.Preview.Title,
			Description: entry.Preview.Description,
			SiteName:    entry.Preview.SiteName,
		}
		if entry.Preview.Image != nil {
			image := entry.Preview.Image.MediaAttachment
			preview.Image = &image
		}
		state.Preview = preview
	}
	return state
}
