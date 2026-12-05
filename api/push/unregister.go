package push

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (p *PushClient) Unregister(ctx context.Context, request *domain.UnregisterPushTokenRequest) (*domain.PushTokenResponse, error) {
	return api.Send[domain.UnregisterPushTokenRequest, domain.PushTokenResponse](ctx, p.client, "POST", "/push/unregister", request)
}
