package media

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *MediaClient) RegisterProgressListener(listener core.MediaProgressListener) {
	c.listenerMu.Lock()
	c.progressListener = listener
	c.listenerMu.Unlock()

	logger.Info("media", "media progress listener registered")
}

func (c *MediaClient) UnregisterProgressListener() {
	c.listenerMu.Lock()
	c.progressListener = nil
	c.listenerMu.Unlock()

	logger.Info("media", "media progress listener unregistered")
}

func (c *MediaClient) notifyMediaProgress(event core.MediaProgressEvent) {
	c.listenerMu.RLock()
	listener := c.progressListener
	c.listenerMu.RUnlock()

	if listener != nil {
		listener.OnMediaProgress(event)
	}
}
