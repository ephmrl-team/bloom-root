package preview

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PreviewClient) RegisterLinkPreviewListener(listener core.LinkPreviewListener) {
	c.listenerMu.Lock()
	c.linkPreviewListener = listener
	c.listenerMu.Unlock()

	logger.Info("preview", "link preview listener registered")

	go func() {
		defer c.runtime.Recover("link-preview-listener")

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

func (c *PreviewClient) UnregisterLinkPreviewListener() {
	c.listenerMu.Lock()
	c.linkPreviewListener = nil
	c.listenerMu.Unlock()

	logger.Info("preview", "link preview listener unregistered")
}
