package media

import (
	"context"
	"errors"
	"io"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaClient) Upload(ctx context.Context, upload *domain.MediaUpload, body io.Reader, contentLength int64, progress func(received, total int64)) error {
	if upload == nil {
		return errors.New("upload is nil")
	}
	return m.client.UploadStream(ctx, upload.Method, upload.URL, upload.Headers, body, contentLength, progress)
}
