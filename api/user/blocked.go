package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) GetBlocked(ctx context.Context) ([]domain.User, error) {
	res, err := api.Send[struct{}, []domain.User](ctx, u.client, "GET", "/user/blocked", nil)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return []domain.User{}, nil
	}
	return *res, nil
}
