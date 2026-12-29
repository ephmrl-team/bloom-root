package media

import "github.com/ephmrl-team/bloom-root/client/core"

type MediaClient struct {
	runtime *core.Runtime
}

func NewMediaClient(runtime *core.Runtime) *MediaClient {
	return &MediaClient{runtime: runtime}
}
