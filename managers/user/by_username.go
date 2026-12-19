package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	return u.userClient.GetByUsername(ctx, username)
}
