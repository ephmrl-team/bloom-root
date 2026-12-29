package preview

import (
	"context"
	"time"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/linkpreview"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PreviewClient) notifyLinkPreviewUpdated(state *domain.LinkPreviewState) {
	if state == nil {
		return
	}

	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", state.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	listener := c.linkPreviewListener
	c.listenerMu.RUnlock()

	if listener != nil {
		listener.OnLinkPreviewUpdated(stateProto)
	}
}

func (c *PreviewClient) clearLinkPreview(chatID int) (*domain.LinkPreviewState, bool) {
	idle := &domain.LinkPreviewState{
		ChatID: chatID,
		Status: domain.LinkPreviewStatusIdle,
	}

	c.linkPreviewMu.Lock()
	entry := c.linkPreviews[chatID]
	if entry == nil {
		c.linkPreviewMu.Unlock()
		return idle, false
	}
	if entry.cancel != nil {
		entry.cancel()
	}
	delete(c.linkPreviews, chatID)
	c.linkPreviewMu.Unlock()

	return idle, true
}

func (c *PreviewClient) CancelLinkPreviewState(chatID int) *domain.LinkPreviewState {
	state, changed := c.clearLinkPreview(chatID)
	if changed {
		c.notifyLinkPreviewUpdated(state)
	}
	return state
}

func (c *PreviewClient) CancelAllLinkPreviews() {
	c.linkPreviewMu.Lock()
	for chatID, entry := range c.linkPreviews {
		if entry.cancel != nil {
			entry.cancel()
		}
		delete(c.linkPreviews, chatID)
	}
	c.linkPreviewMu.Unlock()
}

func (c *PreviewClient) updateLinkPreview(chatID int, rawURL string) *domain.LinkPreviewState {
	urls := linkpreview.ExtractURLs(rawURL, 1)
	if len(urls) == 0 {
		return c.CancelLinkPreviewState(chatID)
	}

	targetURL := urls[0]

	c.linkPreviewMu.Lock()
	if c.linkPreviews == nil {
		c.linkPreviews = make(map[int]*linkPreviewEntry)
	}
	if existing := c.linkPreviews[chatID]; existing != nil {
		if existing.URL == targetURL {
			state := linkPreviewStateFromEntry(chatID, existing)
			c.linkPreviewMu.Unlock()
			return state
		}
		if existing.cancel != nil {
			existing.cancel()
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.linkPreviewGen++
	generation := c.linkPreviewGen
	entry := &linkPreviewEntry{
		URL:        targetURL,
		Status:     domain.LinkPreviewStatusFetching,
		generation: generation,
		cancel:     cancel,
	}
	c.linkPreviews[chatID] = entry
	state := linkPreviewStateFromEntry(chatID, entry)
	c.linkPreviewMu.Unlock()

	c.notifyLinkPreviewUpdated(state)
	go c.runLinkPreview(ctx, chatID, entry, targetURL, generation)

	return state
}

func (c *PreviewClient) runLinkPreview(ctx context.Context, chatID int, entry *linkPreviewEntry, targetURL string, generation uint64) {
	defer c.runtime.Recover("link-preview")

	timer := time.NewTimer(linkPreviewDebounce)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}

	metadata, err := linkpreview.Fetch(ctx, targetURL)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		logger.Warn("preview", "link preview fetch failed", "chat_id", chatID, "url", targetURL, "error", err)
		c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
			entry.Status = domain.LinkPreviewStatusFailed
			entry.Error = err.Error()
		})
		return
	}

	preview := &domain.MediaEnvelopePreview{
		URL:         metadata.URL,
		Title:       metadata.Title,
		Description: metadata.Description,
		SiteName:    metadata.SiteName,
	}

	if metadata.ImageURL == "" {
		c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
			entry.Preview = preview
			entry.Status = domain.LinkPreviewStatusReady
			entry.Error = ""
		})
		return
	}

	c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
		entry.Preview = preview
		entry.Status = domain.LinkPreviewStatusFetchingImage
		entry.Error = ""
	})

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Warn("preview", "link preview credentials load failed", "chat_id", chatID, "error", err)
		c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
			entry.Status = domain.LinkPreviewStatusReady
		})
		return
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	if ctx.Err() != nil {
		return
	}

	image, err := c.uploadPreviewImage(ctx, creds, metadata.ImageURL)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		logger.Warn("preview", "link preview image upload failed", "chat_id", chatID, "error", err)
		c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
			entry.Status = domain.LinkPreviewStatusReady
		})
		return
	}

	previewWithImage := *preview
	previewWithImage.Image = image
	c.setLinkPreviewState(chatID, entry, generation, func(entry *linkPreviewEntry) {
		entry.Preview = &previewWithImage
		entry.Status = domain.LinkPreviewStatusReady
		entry.Error = ""
	})
}

func (c *PreviewClient) setLinkPreviewState(chatID int, entry *linkPreviewEntry, generation uint64, apply func(*linkPreviewEntry)) {
	c.linkPreviewMu.Lock()
	current := c.linkPreviews[chatID]
	if current != entry || entry.generation != generation {
		c.linkPreviewMu.Unlock()
		return
	}
	apply(entry)
	state := linkPreviewStateFromEntry(chatID, entry)
	c.linkPreviewMu.Unlock()

	c.notifyLinkPreviewUpdated(state)
}

func (c *PreviewClient) linkPreviewSnapshot(chatID int, urls []string) *domain.MediaEnvelopePreview {
	c.linkPreviewMu.Lock()
	defer c.linkPreviewMu.Unlock()

	entry := c.linkPreviews[chatID]
	if entry == nil || entry.Preview == nil {
		return nil
	}
	matches := false
	for _, url := range urls {
		if entry.URL == url {
			matches = true
			break
		}
	}
	if !matches {
		return nil
	}

	preview := *entry.Preview
	if entry.Preview.Image != nil {
		image := *entry.Preview.Image
		preview.Image = &image
	}
	return &preview
}
