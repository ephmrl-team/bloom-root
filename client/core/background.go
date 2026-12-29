package core

import (
	"fmt"
	"sync"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

type BackgroundErrorListener interface {
	OnBackgroundError(errorProto []byte)
}

type Background struct {
	mu       sync.RWMutex
	listener BackgroundErrorListener
}

func NewBackground() *Background {
	return &Background{}
}

func (b *Background) Register(listener BackgroundErrorListener) {
	b.mu.Lock()
	b.listener = listener
	b.mu.Unlock()
}

func (b *Background) Unregister() {
	b.mu.Lock()
	b.listener = nil
	b.mu.Unlock()
}

func (b *Background) Report(err error) {
	b.mu.RLock()
	listener := b.listener
	b.mu.RUnlock()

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

func (b *Background) Recover(component string) {
	if r := recover(); r != nil {
		b.Report(fmt.Errorf("%s panic: %v", component, r))
	}
}
