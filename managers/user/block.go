package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) Block(ctx context.Context, userID string) (*domain.UserBlockState, error) {
	return u.userClient.Block(ctx, userID)
}

func (u *UserManager) Unblock(ctx context.Context, userID string) (*domain.UserBlockState, error) {
	return u.userClient.Unblock(ctx, userID)
}

func (u *UserManager) GetBlocked(ctx context.Context) ([]domain.User, error) {
	return u.userClient.GetBlocked(ctx)
}
