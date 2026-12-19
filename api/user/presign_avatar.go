package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) PresignAvatar(ctx context.Context, contentType string) (*domain.PresignedUpload, error) {
	return api.Send[domain.PresignAvatarRequest, domain.PresignedUpload](
		ctx,
		u.client,
		"POST",
		"/user/avatar/presign",
		&domain.PresignAvatarRequest{ContentType: contentType},
	)
}
