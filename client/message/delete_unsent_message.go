package message

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *MessageClient) DeleteUnsentMessage(id int64) ([]byte, error) {
	logger.Info("unsent", "deleting unsent message", "id", id)

	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("unsent", "unsent message delete failed", "id", id, "error", err)
		return nil, err
	}
	if id <= 0 {
		logger.Error("unsent", "unsent message delete failed", "id", id, "reason", "invalid id")
		return nil, fmt.Errorf("%w: %d", domain.ErrUnsentMessageNotFound, id)
	}
	if err := c.runtime.Database.DeleteUnsentMessage(id); err != nil {
		logger.Error("unsent", "unsent message delete failed", "id", id, "error", err)
		return nil, err
	}

	resultProto, err := protocol.Marshal(&protocol.DeletedUnsentMessage{
		Deleted: true,
		Id:      id,
	})
	if err != nil {
		logger.Error("unsent", "unsent message delete marshal failed", "id", id, "error", err)
		return nil, err
	}

	logger.Success("unsent", "unsent message deleted", "id", id)

	return resultProto, nil
}
