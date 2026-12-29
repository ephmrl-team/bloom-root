package presence

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) RegisterRecordingListener(listener core.RecordingListener) {
	c.listenerMu.Lock()
	c.recordingListener = listener
	c.listenerMu.Unlock()

	logger.Info("recording", "recording listener registered")
}

func (c *PresenceClient) UnregisterRecordingListener() {
	c.listenerMu.Lock()
	c.recordingListener = nil
	c.listenerMu.Unlock()

	logger.Info("recording", "recording listener unregistered")
}
