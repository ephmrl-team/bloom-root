package user

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type UserClient struct {
	runtime *core.Runtime

	listenerMu         sync.RWMutex
	userListener       core.UserListener
	blockedSyncMu      sync.Mutex
	blockedSyncRunning bool
	blockedSyncPending bool
}

func NewUserClient(runtime *core.Runtime) *UserClient {
	return &UserClient{runtime: runtime}
}
