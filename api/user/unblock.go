package user

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) Unblock(ctx context.Context, userID string) (*domain.UserBlockState, error) {
	return api.Send[struct{}, domain.UserBlockState](
		ctx,
		u.client,
		"POST",
		fmt.Sprintf("/user/%s/unblock", userID),
		nil,
	)
}
