package media

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaClient) Quota(ctx context.Context) (*domain.MediaQuota, error) {
	return api.Send[struct{}, domain.MediaQuota](
		ctx,
		m.client,
		"GET",
		"/media/quota",
		nil,
	)
}
