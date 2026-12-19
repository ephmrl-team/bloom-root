package media

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaManager) Quota(ctx context.Context) (*domain.MediaQuota, error) {
	return m.mediaClient.Quota(ctx)
}

func (m *MediaManager) ListFiles(ctx context.Context, limit int, beforeID int64) (*domain.MediaFileList, error) {
	return m.mediaClient.ListFiles(ctx, limit, beforeID)
}

func (m *MediaManager) DeleteFile(ctx context.Context, id int64) error {
	return m.mediaClient.DeleteFile(ctx, id)
}
