package push

import (
	"github.com/ephmrl-team/bloom-root/api"
)

type PushClient struct {
	client *api.Client
}

func NewPushClient(client *api.Client) *PushClient {
	return &PushClient{
		client: client,
	}
}
