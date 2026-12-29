package presence

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type PresenceClient struct {
	runtime *core.Runtime

	activeChatID int
	activeChatMu sync.Mutex
	presence     map[int]core.ChatPresence
	presenceMu   sync.RWMutex

	listenerMu        sync.RWMutex
	typingListener    core.TypingListener
	recordingListener core.RecordingListener
}

func NewPresenceClient(runtime *core.Runtime) *PresenceClient {
	return &PresenceClient{
		runtime:  runtime,
		presence: make(map[int]core.ChatPresence),
	}
}
