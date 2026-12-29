package session

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
)

type SessionClient struct {
	runtime *core.Runtime

	credentials   *domain.SavedCredentials
	credentialsMu sync.RWMutex
	sessionMu     sync.Mutex
}

func NewSessionClient(runtime *core.Runtime) *SessionClient {
	return &SessionClient{runtime: runtime}
}
