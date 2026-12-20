package media

import (
	"context"
	"io"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaManager) Presign(ctx context.Context, key string, size int64) (*domain.PresignMediaResponse, error) {
	return m.mediaClient.Presign(ctx, key, size)
}

func (m *MediaManager) Upload(ctx context.Context, upload *domain.MediaUpload, body io.Reader, contentLength int64, progress func(received, total int64)) error {
	return m.mediaClient.Upload(ctx, upload, body, contentLength, progress)
}

func (m *MediaManager) Confirm(ctx context.Context, key string, meta string) (*domain.ConfirmMediaResponse, error) {
	return m.mediaClient.Confirm(ctx, key, meta)
}

func (m *MediaManager) Download(ctx context.Context, rawURL string, progress func(received, total int64)) (io.ReadCloser, int64, error) {
	return m.mediaClient.Download(ctx, rawURL, progress)
}
