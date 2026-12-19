package media

import (
	"context"
	"io"
)

func (m *MediaClient) Download(ctx context.Context, rawURL string, progress func(received, total int64)) (io.ReadCloser, int64, error) {
	return m.client.DownloadStream(ctx, rawURL, nil, progress)
}
