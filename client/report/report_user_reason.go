package report

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ReportClient) ReportUserReason(token *core.CancelToken, userID, reason string) ([]byte, error) {
	return c.ReportUser(token, &domain.ReportRequest{UserID: userID, Reason: reason})
}
