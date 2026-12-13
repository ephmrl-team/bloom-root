package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) Delete(ctx context.Context) (*domain.SuccessResponse, error) {
	return api.Send[struct{}, domain.SuccessResponse](ctx, u.client, "POST", "/user/delete", nil)
}
