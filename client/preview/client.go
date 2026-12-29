package preview

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type PreviewClient struct {
	runtime *core.Runtime

	listenerMu          sync.RWMutex
	linkPreviewListener core.LinkPreviewListener
	linkPreviewMu       sync.Mutex
	linkPreviews        map[int]*linkPreviewEntry
	linkPreviewGen      uint64
}

func NewPreviewClient(runtime *core.Runtime) *PreviewClient {
	return &PreviewClient{
		runtime:      runtime,
		linkPreviews: make(map[int]*linkPreviewEntry),
	}
}
