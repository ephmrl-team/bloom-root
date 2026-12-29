package push

import "github.com/ephmrl-team/bloom-root/client/core"

type PushClient struct {
	runtime *core.Runtime
}

func NewPushClient(runtime *core.Runtime) *PushClient {
	return &PushClient{runtime: runtime}
}
