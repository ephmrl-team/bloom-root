package media

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaClient) Confirm(ctx context.Context, key string, meta string) (*domain.ConfirmMediaResponse, error) {
	return api.Send[domain.ConfirmMediaRequest, domain.ConfirmMediaResponse](
		ctx,
		m.client,
		"POST",
		"/media/confirm",
		&domain.ConfirmMediaRequest{Key: key, Meta: meta},
	)
}
