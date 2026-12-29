package favorite

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type FavoriteClient struct {
	runtime *core.Runtime
	mu      sync.Mutex
}

func NewFavoriteClient(runtime *core.Runtime) *FavoriteClient {
	return &FavoriteClient{runtime: runtime}
}
