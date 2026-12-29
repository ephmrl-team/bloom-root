package client

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

type BackgroundErrorListener interface {
	OnBackgroundError(errorProto []byte)
}

func (c *BloomClient) RegisterBackgroundErrorListener(listener BackgroundErrorListener) {
	c.listenerMu.Lock()
	c.backgroundErrorListener = listener
	c.listenerMu.Unlock()
}

func (c *BloomClient) UnregisterBackgroundErrorListener() {
	c.listenerMu.Lock()
	c.backgroundErrorListener = nil
	c.listenerMu.Unlock()
}

func (c *BloomClient) reportBackgroundError(err error) {
	c.listenerMu.RLock()
	listener := c.backgroundErrorListener
	c.listenerMu.RUnlock()

	logger.Error("background", "background error", "error", err)

	if listener == nil {
		return
	}

	payload, marshalErr := protocol.Marshal(&protocol.BackgroundError{Error: err.Error()})
	if marshalErr != nil {
		logger.Error("background", "background error marshal failed", "error", marshalErr)
		return
	}

	listener.OnBackgroundError(payload)
}

func (c *BloomClient) recoverBackground(component string) {
	if r := recover(); r != nil {
		c.reportBackgroundError(fmt.Errorf("%s panic: %v", component, r))
	}
}
