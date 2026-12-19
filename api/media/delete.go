package media

import (
	"context"
	"fmt"

	"github.com/ephmrl-team/bloom-root/api"
)

func (m *MediaClient) DeleteFile(ctx context.Context, id int64) error {
	return api.SendNoContent[struct{}](
		ctx,
		m.client,
		"DELETE",
		fmt.Sprintf("/media/files/%d", id),
		nil,
	)
}
