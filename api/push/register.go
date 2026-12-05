package push

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (p *PushClient) Register(ctx context.Context, request *domain.RegisterPushTokenRequest) (*domain.PushTokenResponse, error) {
	return api.Send[domain.RegisterPushTokenRequest, domain.PushTokenResponse](ctx, p.client, "POST", "/push/register", request)
}
