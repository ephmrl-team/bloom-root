package media

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type MediaClient struct {
	runtime *core.Runtime

	listenerMu       sync.RWMutex
	progressListener core.MediaProgressListener
}

func NewMediaClient(runtime *core.Runtime) *MediaClient {
	return &MediaClient{runtime: runtime}
}
