package report

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *ReportClient) ReportUser(token *core.CancelToken, req *domain.ReportRequest) ([]byte, error) {
	logger.Info("report", "submitting report", "user_id", req.UserID, "reason", req.Reason)

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("report", "report failed", "user_id", req.UserID, "error", err)
		return nil, err
	}

	if err := c.runtime.ReportManager.Create(token.Context(), req); err != nil {
		logger.Error("report", "report failed", "user_id", req.UserID, "reporter_id", creds.UserID, "error", err)
		return nil, err
	}

	resProto, err := protocol.Marshal(mappers.MapSuccessToProto(true))
	if err != nil {
		logger.Error("report", "report marshal failed", "user_id", req.UserID, "error", err)
		return nil, err
	}

	logger.Success("report", "report submitted", "user_id", req.UserID, "reporter_id", creds.UserID)

	return resProto, nil
}
