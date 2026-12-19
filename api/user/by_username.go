package user

import (
	"context"
	"net/url"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	return api.Send[struct{}, domain.User](
		ctx,
		u.client,
		"GET",
		"/user/username/"+url.PathEscape(username),
		nil,
	)
}
