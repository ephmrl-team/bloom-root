package client

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *BloomClient) ReportUserReason(token *CancelToken, userID, reason string) ([]byte, error) {
	return c.ReportUser(token, &domain.ReportRequest{UserID: userID, Reason: reason})
}

func (c *BloomClient) ReportUser(token *CancelToken, req *domain.ReportRequest) ([]byte, error) {
	logger.Info("report", "submitting report", "user_id", req.UserID, "reason", req.Reason)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("report", "report failed", "user_id", req.UserID, "error", err)
		return nil, err
	}

	if err := c.reportManager.Create(token.context(), req); err != nil {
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
