package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) ConfirmAvatar(ctx context.Context, key string) (*domain.User, error) {
	return api.Send[domain.ConfirmAvatarRequest, domain.User](
		ctx,
		u.client,
		"POST",
		"/user/avatar/confirm",
		&domain.ConfirmAvatarRequest{Key: key},
	)
}
