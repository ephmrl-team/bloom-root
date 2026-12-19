package media

import (
	"context"
	"fmt"
	"strings"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *MediaClient) ListFiles(ctx context.Context, limit int, beforeID int64) (*domain.MediaFileList, error) {
	params := make([]string, 0, 2)
	if limit > 0 {
		params = append(params, fmt.Sprintf("limit=%d", limit))
	}
	if beforeID > 0 {
		params = append(params, fmt.Sprintf("before_id=%d", beforeID))
	}
	path := "/media/files"
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	return api.Send[struct{}, domain.MediaFileList](
		ctx,
		m.client,
		"GET",
		path,
		nil,
	)
}
