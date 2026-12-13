package report

import (
	"context"

	"github.com/ephmrl-team/bloom-root/api"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (r *ReportClient) Create(ctx context.Context, req *domain.ReportRequest) (*domain.SuccessResponse, error) {
	return api.Send[domain.ReportRequest, domain.SuccessResponse](ctx, r.client, "POST", "/report", req)
}
