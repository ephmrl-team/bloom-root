package user

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserManager) PresignAvatar(ctx context.Context, contentType string) (*domain.PresignedUpload, error) {
	return u.userClient.PresignAvatar(ctx, contentType)
}

func (u *UserManager) UploadAvatar(ctx context.Context, upload *domain.PresignedUpload, data []byte) error {
	return u.userClient.UploadAvatar(ctx, upload, data)
}

func (u *UserManager) ConfirmAvatar(ctx context.Context, key string) (*domain.User, error) {
	return u.userClient.ConfirmAvatar(ctx, key)
}

func (u *UserManager) ConfirmAvatarWithThumbhash(ctx context.Context, key string, thumbhash *string) (*domain.User, error) {
	return u.userClient.ConfirmAvatarWithThumbhash(ctx, key, thumbhash)
}

func (u *UserManager) DeleteAvatar(ctx context.Context) (*domain.User, error) {
	return u.userClient.DeleteAvatar(ctx)
}
