package media

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaClient) Presign(ctx context.Context, key string, size int64) (*domain.PresignMediaResponse, error) {
	return api.Send[domain.PresignMediaRequest, domain.PresignMediaResponse](
		ctx,
		m.client,
		"POST",
		"/media/presign",
		&domain.PresignMediaRequest{Key: key, Size: size},
	)
}
