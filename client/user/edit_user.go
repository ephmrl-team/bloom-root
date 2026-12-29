package user

import (
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) EditUser(token *core.CancelToken, req *EditRequest) ([]byte, error) {
	logger.Info("user", "editing current user")

	creds, err := c.runtime.Session.GetCredentials()
	if err != nil {
		logger.Error("user", "user edit failed", "error", err)
		return nil, err
	}

	var username *string
	if req.HasUsername {
		username = &req.Username
	}

	var displayName *string
	if req.HasDisplayName {
		displayName = &req.DisplayName
	}

	var description *string
	if req.HasDescription {
		description = &req.Description
	}

	editedUser, err := c.runtime.UserManager.Edit(
		token.Context(),
		username,
		displayName,
		description,
	)
	if err != nil {
		logger.Error("user", "user edit failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if editedUser == nil || editedUser.User.ID != creds.UserID {
		logger.Error("user", "edited user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: edited user ID mismatch", domain.ErrIdentityMismatch)
	}
	if _, err := mappers.ConvertUserToIdentity(&editedUser.User); err != nil {
		logger.Error("user", "edited user verification failed", "user_id", editedUser.User.ID, "error", err)
		return nil, fmt.Errorf("failed to verify edited user: %w", err)
	}

	err = c.runtime.Database.SaveUser(&editedUser.User)
	if err != nil {
		logger.Error("user", "edited user save failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	c.ApplyUserBlockState(&editedUser.User)

	editedUserBytes, err := json.Marshal(editedUser.User)
	if err != nil {
		logger.Error("user", "edited user marshal failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	_ = c.runtime.Session.UpdateCredentialsUserJSON(editedUserBytes)

	editedUserProto, err := protocol.Marshal(mappers.MapUserToProto(&editedUser.User))
	if err != nil {
		logger.Error("user", "edited user marshal failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	c.UpdateUser(editedUserProto)

	logger.Success("user", "user edited", "user_id", editedUser.User.ID)

	return editedUserProto, nil
}
