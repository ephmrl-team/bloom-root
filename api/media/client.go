package media

import (
	"github.com/ephmrl-team/bloom-root/api"
)

type MediaClient struct {
	client *api.Client
}

func NewMediaClient(client *api.Client) *MediaClient {
	return &MediaClient{
		client: client,
	}
}
