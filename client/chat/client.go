package chat

import (
	"context"
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type ChatClient struct {
	runtime *core.Runtime

	listenerMu       sync.RWMutex
	chatsListener    core.ChatsListener
	syncCancel       context.CancelFunc
	syncDone         chan struct{}
	syncMu           sync.Mutex
	lastChatsHash    [32]byte
	hasLastChatsHash bool
}

func NewChatClient(runtime *core.Runtime) *ChatClient {
	return &ChatClient{runtime: runtime}
}
