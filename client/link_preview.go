package client

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/linkpreview"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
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

func (c *BloomClient) notifyLinkPreviewUpdated(state *domain.LinkPreviewState) {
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

func (c *BloomClient) clearLinkPreview(chatID int) (*domain.LinkPreviewState, bool) {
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

func (c *BloomClient) cancelLinkPreview(chatID int) *domain.LinkPreviewState {
	state, changed := c.clearLinkPreview(chatID)
	if changed {
		c.notifyLinkPreviewUpdated(state)
	}
	return state
}

func (c *BloomClient) cancelAllLinkPreviews() {
	c.linkPreviewMu.Lock()
	for chatID, entry := range c.linkPreviews {
		if entry.cancel != nil {
			entry.cancel()
		}
		delete(c.linkPreviews, chatID)
	}
	c.linkPreviewMu.Unlock()
}

func (c *BloomClient) updateLinkPreview(chatID int, rawURL string) *domain.LinkPreviewState {
	urls := linkpreview.ExtractURLs(rawURL, 1)
	if len(urls) == 0 {
		return c.cancelLinkPreview(chatID)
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

func (c *BloomClient) runLinkPreview(ctx context.Context, chatID int, entry *linkPreviewEntry, targetURL string, generation uint64) {
	defer c.recoverBackground("link-preview")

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

	creds, err := c.loadMediaCredentials()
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

func (c *BloomClient) setLinkPreviewState(chatID int, entry *linkPreviewEntry, generation uint64, apply func(*linkPreviewEntry)) {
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

func (c *BloomClient) linkPreviewSnapshot(chatID int, urls []string) *domain.MediaEnvelopePreview {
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

func (c *BloomClient) prepareMessageContent(chatID int, content string) string {
	envelope, isEnvelope := mappers.ParseMediaEnvelope([]byte(content))
	if isEnvelope && envelope.Preview != nil {
		return content
	}
	text := content
	if isEnvelope {
		text = envelope.Text
	}
	urls := linkpreview.ExtractURLs(text, 100)
	if len(urls) == 0 {
		return content
	}

	preview := c.linkPreviewSnapshot(chatID, urls)
	if preview == nil {
		return content
	}

	result := domain.MediaEnvelope{
		Type:    domain.MediaEnvelopeType,
		Version: domain.MediaEnvelopeVersion,
		Text:    content,
	}
	if isEnvelope {
		result = *envelope
	}
	result.Preview = preview
	encoded, err := json.Marshal(result)
	if err != nil {
		logger.Warn("preview", "link preview marshal failed", "error", err)
		return content
	}
	if len(encoded) > domain.MaxMediaEnvelopeSize {
		logger.Warn("preview", "link preview skipped", "reason", "envelope too large", "size", len(encoded))
		return content
	}
	return string(encoded)
}

func (c *BloomClient) UpdateLinkPreview(chatID int, url string) ([]byte, error) {
	logger.Info("preview", "updating link preview", "chat_id", chatID, "url_length", len(url))

	if _, err := c.getCredentials(); err != nil {
		logger.Error("preview", "link preview update failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview update failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	state := c.updateLinkPreview(chatID, url)
	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}

func (c *BloomClient) GetLinkPreview(chatID int) ([]byte, error) {
	logger.Info("preview", "loading link preview", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("preview", "link preview load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview load failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	c.linkPreviewMu.Lock()
	entry := c.linkPreviews[chatID]
	if entry == nil {
		state := &domain.LinkPreviewState{ChatID: chatID, Status: domain.LinkPreviewStatusIdle}
		c.linkPreviewMu.Unlock()
		stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
		if err != nil {
			logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
			return nil, err
		}
		return stateProto, nil
	}
	state := linkPreviewStateFromEntry(chatID, entry)
	c.linkPreviewMu.Unlock()

	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}

func (c *BloomClient) CancelLinkPreview(chatID int) ([]byte, error) {
	logger.Info("preview", "canceling link preview", "chat_id", chatID)

	if _, err := c.getCredentials(); err != nil {
		logger.Error("preview", "link preview cancel failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	if chatID <= 0 {
		logger.Error("preview", "link preview cancel failed", "chat_id", chatID, "reason", "invalid chat id")
		return nil, fmt.Errorf("%w: chat %d not found", domain.ErrInvalidChat, chatID)
	}

	state := c.cancelLinkPreview(chatID)
	stateProto, err := protocol.Marshal(mappers.MapLinkPreviewStateToProto(state))
	if err != nil {
		logger.Error("preview", "link preview state marshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	return stateProto, nil
}

func (c *BloomClient) RegisterLinkPreviewListener(listener LinkPreviewListener) {
	c.listenerMu.Lock()
	c.linkPreviewListener = listener
	c.listenerMu.Unlock()

	logger.Info("preview", "link preview listener registered")

	go func() {
		defer c.recoverBackground("link-preview-listener")

		c.linkPreviewMu.Lock()
		states := make([]*domain.LinkPreviewState, 0, len(c.linkPreviews))
		for chatID, entry := range c.linkPreviews {
			states = append(states, linkPreviewStateFromEntry(chatID, entry))
		}
		c.linkPreviewMu.Unlock()

		for _, state := range states {
			c.notifyLinkPreviewUpdated(state)
		}
	}()
}

func (c *BloomClient) UnregisterLinkPreviewListener() {
	c.listenerMu.Lock()
	c.linkPreviewListener = nil
	c.listenerMu.Unlock()

	logger.Info("preview", "link preview listener unregistered")
}

func (c *BloomClient) uploadPreviewImage(ctx context.Context, creds *domain.SavedCredentials, imageURL string) (*domain.MediaEnvelopeAttachment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, mimeType, err := linkpreview.DownloadImage(ctx, imageURL)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root := c.storagePath
	if root == "" {
		root = os.TempDir()
	}
	tempDir := filepath.Join(root, "media-tmp")
	if err := os.MkdirAll(tempDir, 0o700); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(tempDir, "preview-*.tmp")
	if err != nil {
		return nil, err
	}
	imagePath := file.Name()
	defer os.Remove(imagePath)
	_, writeErr := file.Write(body)
	closeErr := file.Close()
	if writeErr != nil {
		return nil, writeErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	attachment, err := c.uploadMedia(ctx, creds, &domain.MediaUploadInput{
		Path:     imagePath,
		Name:     "preview",
		MimeType: mimeType,
		Kind:     domain.MediaKindImage,
	})
	if err != nil {
		return nil, err
	}
	keyValue, err := c.database.GetMediaKey(attachment.ID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeMediaEnvelopeAttachment(domain.MediaEnvelopeAttachment{
		MediaAttachment: *attachment,
		FileKey:         keyValue,
	})
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
