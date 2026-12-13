package report

import (
	"context"

	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *ReportManager) Create(ctx context.Context, req *domain.ReportRequest) error {
	_, err := m.reportClient.Create(ctx, req)
	return err
}
