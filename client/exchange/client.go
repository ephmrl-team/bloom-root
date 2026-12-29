package exchange

import (
	"context"
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

type ExchangeClient struct {
	runtime *core.Runtime

	exchangeSecretKeys   *identity.SecretKeys
	exchangeUserIdentity *identity.User
	exchangeCancel       context.CancelFunc
	exchangeMu           sync.Mutex
}

func NewExchangeClient(runtime *core.Runtime) *ExchangeClient {
	return &ExchangeClient{runtime: runtime}
}
