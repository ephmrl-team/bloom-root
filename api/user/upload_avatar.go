package user

import (
	"context"
	"errors"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (u *UserClient) UploadAvatar(ctx context.Context, upload *domain.PresignedUpload, data []byte) error {
	if upload == nil {
		return errors.New("upload is nil")
	}

	return u.client.Upload(ctx, upload.Method, upload.URL, upload.Headers, data)
}
