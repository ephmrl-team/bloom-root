package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

const userCacheTTL = 5 * time.Minute

type EditRequest struct {
	Username    string
	HasUsername bool

	DisplayName    string
	HasDisplayName bool

	Description    string
	HasDescription bool
}

func (c *BloomClient) GetMe(token *CancelToken) ([]byte, error) {
	logger.Info("user", "loading current user")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "current user load failed", "error", err)
		return nil, err
	}

	user, err := c.userManager.GetMe(token.context())
	if err != nil {
		logger.Error("user", "current user load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "current user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: current user ID mismatch", domain.ErrIdentityMismatch)
	}

	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "current user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify current user: %w", err)
	}

	err = c.database.SaveUser(user)
	if err != nil {
		logger.Error("user", "current user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.applyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	if !bytes.Equal(userBytes, creds.UserJSON) {
		c.updateCredentialsUserJSON(userBytes)
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.updateUser(userProto)

	logger.Success("user", "current user loaded", "user_id", user.ID)

	return userProto, nil
}

func (c *BloomClient) SearchUsers(token *CancelToken, query string) ([]byte, error) {
	logger.Info("user", "searching users", "query_length", len(query))

	users, err := c.userManager.Search(token.context(), query)
	if err != nil {
		logger.Error("user", "user search failed", "query_length", len(query), "error", err)
		return nil, err
	}
	if users == nil || len(*users) == 0 {
		logger.Info("user", "users searched", "count", 0)
		return protocol.Marshal(&protocol.UserList{})
	}

	for i := range *users {
		if _, err := mappers.ConvertUserToIdentity(&(*users)[i]); err != nil {
			logger.Error("user", "search result verification failed", "user_id", (*users)[i].ID, "error", err)
			return nil, fmt.Errorf("failed to verify user %s from search results: %w", (*users)[i].ID, err)
		}
	}

	err = c.database.SaveUsers(*users)
	if err != nil {
		logger.Warn("user", "search results save failed", "count", len(*users), "error", err)
		return nil, err
	}

	c.applyUsersBlockState(*users)

	usersProto, err := protocol.Marshal(mappers.MapUserListToProto(*users))
	if err != nil {
		logger.Error("user", "search results marshal failed", "count", len(*users), "error", err)
		return nil, err
	}

	logger.Success("user", "users searched", "count", len(*users))

	return usersProto, nil
}

func (c *BloomClient) EditUser(token *CancelToken, req *EditRequest) ([]byte, error) {
	logger.Info("user", "editing current user")

	creds, err := c.getCredentials()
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

	editedUser, err := c.userManager.Edit(
		token.context(),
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

	err = c.database.SaveUser(&editedUser.User)
	if err != nil {
		logger.Error("user", "edited user save failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	c.applyUserBlockState(&editedUser.User)

	editedUserBytes, err := json.Marshal(editedUser.User)
	if err != nil {
		logger.Error("user", "edited user marshal failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	_ = c.updateCredentialsUserJSON(editedUserBytes)

	editedUserProto, err := protocol.Marshal(mappers.MapUserToProto(&editedUser.User))
	if err != nil {
		logger.Error("user", "edited user marshal failed", "user_id", editedUser.User.ID, "error", err)
		return nil, err
	}

	c.updateUser(editedUserProto)

	logger.Success("user", "user edited", "user_id", editedUser.User.ID)

	return editedUserProto, nil
}

func (c *BloomClient) UploadAvatar(token *CancelToken, data []byte, contentType string) ([]byte, error) {
	return c.uploadAvatar(token, data, contentType, "")
}

func (c *BloomClient) UploadAvatarWithThumbhash(token *CancelToken, data []byte, contentType, thumbhash string) ([]byte, error) {
	return c.uploadAvatar(token, data, contentType, thumbhash)
}

func (c *BloomClient) uploadAvatar(token *CancelToken, data []byte, contentType, thumbhash string) ([]byte, error) {
	logger.Info("user", "uploading avatar", "size", len(data))

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "avatar upload failed", "error", err)
		return nil, err
	}

	if len(data) == 0 {
		logger.Error("user", "avatar upload failed", "user_id", creds.UserID, "reason", "avatar is empty")
		return nil, domain.ErrEmptyAvatar
	}

	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	var thumbhashPtr *string
	if strings.TrimSpace(thumbhash) != "" {
		normalized, err := thumbhashNormalize(thumbhash)
		if err != nil {
			logger.Error("user", "avatar thumbhash invalid", "user_id", creds.UserID, "error", err)
			return nil, fmt.Errorf("%w: %v", domain.ErrAvatarThumbhash, err)
		}
		thumbhashPtr = &normalized
	} else if encoded, _, _, err := encodeThumbhashBytes(data); err == nil {
		thumbhashPtr = &encoded
	} else {
		logger.Warn("user", "avatar thumbhash skipped", "user_id", creds.UserID, "error", err)
	}

	upload, err := c.userManager.PresignAvatar(token.context(), contentType)
	if err != nil {
		logger.Error("user", "avatar presign failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if upload == nil || upload.URL == "" || upload.Key == "" {
		logger.Error("user", "avatar presign failed", "user_id", creds.UserID, "reason", "invalid upload response")
		return nil, domain.ErrInvalidAvatarUpload
	}

	if err := c.userManager.UploadAvatar(token.context(), upload, data); err != nil {
		logger.Error("user", "avatar upload failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	user, err := c.userManager.ConfirmAvatarWithThumbhash(token.context(), upload.Key, thumbhashPtr)
	if err != nil {
		logger.Error("user", "avatar confirm failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "avatar user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: avatar user ID mismatch", domain.ErrIdentityMismatch)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "avatar user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify avatar user: %w", err)
	}

	err = c.database.SaveUser(user)
	if err != nil {
		logger.Error("user", "avatar user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.applyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	_ = c.updateCredentialsUserJSON(userBytes)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.updateUser(userProto)

	logger.Success("user", "avatar uploaded", "user_id", user.ID)

	return userProto, nil
}

func (c *BloomClient) DeleteAvatar(token *CancelToken) ([]byte, error) {
	logger.Info("user", "deleting avatar")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "avatar delete failed", "error", err)
		return nil, err
	}

	user, err := c.userManager.DeleteAvatar(token.context())
	if err != nil {
		logger.Error("user", "avatar delete failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}
	if user == nil || user.ID != creds.UserID {
		logger.Error("user", "avatar user mismatch", "user_id", creds.UserID)
		return nil, fmt.Errorf("%w: avatar user ID mismatch", domain.ErrIdentityMismatch)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "avatar user verification failed", "user_id", user.ID, "error", err)
		return nil, fmt.Errorf("failed to verify avatar user: %w", err)
	}

	err = c.database.SaveUser(user)
	if err != nil {
		logger.Error("user", "avatar user save failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.applyUserBlockState(user)

	userBytes, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	_ = c.updateCredentialsUserJSON(userBytes)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "avatar user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.updateUser(userProto)

	logger.Success("user", "avatar deleted", "user_id", user.ID)

	return userProto, nil
}

func (c *BloomClient) GetUser(token *CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user", "user_id", userID)

	if err := c.syncRemoteBlockedUsers(token.context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}

	user, err := c.userManager.Get(token.context(), userID)
	if err != nil {
		logger.Error("user", "user load failed", "user_id", userID, "error", err)
		return nil, err
	}
	if user == nil {
		logger.Warn("user", "user not found", "user_id", userID)
		return nil, fmt.Errorf("%w: user %s not found", domain.ErrNilUser, userID)
	}

	if user.ID != userID {
		logger.Error("user", "user mismatch", "user_id", userID, "actual_user_id", user.ID)
		return nil, fmt.Errorf("%w: requested %s, got %s", domain.ErrIdentityMismatch, userID, user.ID)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "user verification failed", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to verify user %s: %w", userID, err)
	}

	err = c.database.SaveUser(user)
	if err != nil {
		logger.Error("user", "user save failed", "user_id", userID, "error", err)
		return nil, err
	}

	c.applyUserBlockState(user)

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user loaded", "user_id", userID)

	return userProto, nil
}

func (c *BloomClient) getOrFetchUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := c.database.GetUser(userID)
	if err != nil {
		logger.Error("user", "local user load failed", "user_id", userID, "error", err)
		return nil, err
	}

	if user != nil && !user.CachedAt.IsZero() {
		age := time.Since(user.CachedAt)
		if age >= 0 && age < userCacheTTL {
			logger.Info("user", "user cache hit", "user_id", userID)
			verified, err := verifyUser(user, userID)
			if err != nil {
				return nil, err
			}
			c.applyUserBlockState(verified)
			return verified, nil
		}
	}

	logger.Info("user", "fetching user", "user_id", userID)

	user, err = c.userManager.Get(ctx, userID)
	if err != nil {
		logger.Error("user", "user fetch failed", "user_id", userID, "error", err)
		return nil, err
	}
	if user == nil {
		logger.Warn("user", "user not found", "user_id", userID)
		return nil, fmt.Errorf("%w: user %s not found", domain.ErrNilUser, userID)
	}

	if err := c.database.SaveUser(user); err != nil {
		logger.Error("user", "fetched user save failed", "user_id", userID, "error", err)
		return nil, err
	}

	verified, err := verifyUser(user, userID)
	if err != nil {
		return nil, err
	}
	c.applyUserBlockState(verified)
	return verified, nil
}

func verifyUser(user *domain.User, userID string) (*domain.User, error) {
	if user.ID != userID {
		logger.Error("user", "user mismatch", "user_id", userID, "actual_user_id", user.ID)
		return nil, fmt.Errorf("%w: requested %s, got %s", domain.ErrIdentityMismatch, userID, user.ID)
	}
	if _, err := mappers.ConvertUserToIdentity(user); err != nil {
		logger.Error("user", "user verification failed", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to verify user %s: %w", userID, err)
	}

	return user, nil
}

func (c *BloomClient) GetOrFetchUser(token *CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user from cache", "user_id", userID)

	if err := c.syncRemoteBlockedUsers(token.context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}

	user, err := c.getOrFetchUser(token.context(), userID)
	if err != nil {
		logger.Error("user", "user load failed", "user_id", userID, "error", err)
		return nil, err
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user loaded", "user_id", userID)

	return userProto, nil
}

func (c *BloomClient) GetOrFetchMe(token *CancelToken) ([]byte, error) {
	logger.Info("user", "loading current user from cache")

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "current user load failed", "error", err)
		return nil, err
	}

	user, err := c.getOrFetchUser(token.context(), creds.UserID)
	if err != nil {
		logger.Error("user", "current user load failed", "user_id", creds.UserID, "error", err)
		return nil, err
	}

	userJSON, err := json.Marshal(user)
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	if !bytes.Equal(userJSON, creds.UserJSON) {
		c.updateCredentialsUserJSON(userJSON)
	}

	userProto, err := protocol.Marshal(mappers.MapUserToProto(user))
	if err != nil {
		logger.Error("user", "current user marshal failed", "user_id", user.ID, "error", err)
		return nil, err
	}

	c.updateUser(userProto)

	logger.Success("user", "current user loaded", "user_id", user.ID)

	return userProto, nil
}

func (c *BloomClient) updateUser(userProto []byte) {
	c.listenerMu.RLock()
	userListener := c.userListener
	c.listenerMu.RUnlock()

	if userListener != nil {
		logger.Info("user", "user listener notified")
		userListener.OnUserUpdated(userProto)
	}
}

func (c *BloomClient) getBlockedUserSet() map[string]struct{} {
	userIDs, err := c.database.GetBlockedUsers()
	if err != nil {
		logger.Warn("user", "blocked users load failed", "error", err)
		return nil
	}

	set := make(map[string]struct{}, len(userIDs))
	for _, userID := range userIDs {
		set[userID] = struct{}{}
	}

	return set
}

func (c *BloomClient) applyUserBlockState(user *domain.User) {
	if user == nil {
		return
	}

	set := c.getBlockedUserSet()
	_, user.IsBlocked = set[user.ID]
}

func (c *BloomClient) applyUsersBlockState(users []domain.User) {
	set := c.getBlockedUserSet()
	for i := range users {
		_, users[i].IsBlocked = set[users[i].ID]
	}
}

func (c *BloomClient) syncRemoteBlockedUsers(ctx context.Context) error {
	users, err := c.userManager.GetBlocked(ctx)
	if err != nil {
		return err
	}

	userIDs := make([]string, 0, len(users))
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	return c.database.SyncBlockedUsers(userIDs)
}

func (c *BloomClient) refreshBlockedUsers() {
	c.blockedSyncMu.Lock()
	if c.blockedSyncRunning {
		c.blockedSyncPending = true
		c.blockedSyncMu.Unlock()
		return
	}
	c.blockedSyncRunning = true
	c.blockedSyncMu.Unlock()

	go func() {
		defer func() {
			c.blockedSyncMu.Lock()
			c.blockedSyncRunning = false
			c.blockedSyncPending = false
			c.blockedSyncMu.Unlock()
		}()
		defer c.recoverBackground("blocked-users-sync")

		for {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := c.syncRemoteBlockedUsers(ctx)
			cancel()
			if err != nil {
				logger.Warn("user", "blocked users sync failed", "error", err)
			}

			c.notifyChatsUpdatedLocal()

			c.blockedSyncMu.Lock()
			if !c.blockedSyncPending {
				c.blockedSyncMu.Unlock()
				return
			}
			c.blockedSyncPending = false
			c.blockedSyncMu.Unlock()
		}
	}()
}

func (c *BloomClient) RegisterUserListener(listener UserListener) {
	c.listenerMu.Lock()
	c.userListener = listener
	c.listenerMu.Unlock()

	logger.Info("user", "user listener registered")

	go func() {
		defer c.recoverBackground("user-listener-refresh")

		if _, err := c.GetOrFetchMe(nil); err != nil {
			logger.Warn("user", "current user refresh failed", "error", err)
		}
	}()
}

func (c *BloomClient) UnregisterUserListener() {
	c.listenerMu.Lock()
	c.userListener = nil
	c.listenerMu.Unlock()

	logger.Info("user", "user listener unregistered")
}

func (c *BloomClient) BlockUser(token *CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "blocking user", "user_id", userID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "block user failed", "user_id", userID, "error", err)
		return nil, err
	}

	state, err := c.userManager.Block(token.context(), userID)
	if err != nil {
		logger.Error("user", "block user failed", "user_id", userID, "error", err)
		return nil, err
	}

	if err := c.database.SetUserBlocked(state.UserID); err != nil {
		logger.Warn("user", "blocked user save failed", "user_id", state.UserID, "error", err)
	}
	c.refreshBlockedUsers()

	stateProto, err := protocol.Marshal(mappers.MapUserBlockStateToProto(state))
	if err != nil {
		logger.Error("user", "block user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user blocked", "user_id", state.UserID, "blocker_id", creds.UserID)

	return stateProto, nil
}

func (c *BloomClient) UnblockUser(token *CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "unblocking user", "user_id", userID)

	creds, err := c.getCredentials()
	if err != nil {
		logger.Error("user", "unblock user failed", "user_id", userID, "error", err)
		return nil, err
	}

	state, err := c.userManager.Unblock(token.context(), userID)
	if err != nil {
		logger.Error("user", "unblock user failed", "user_id", userID, "error", err)
		return nil, err
	}

	if err := c.database.DeleteUserBlocked(state.UserID); err != nil {
		logger.Warn("user", "blocked user delete failed", "user_id", state.UserID, "error", err)
	}
	c.refreshBlockedUsers()

	stateProto, err := protocol.Marshal(mappers.MapUserBlockStateToProto(state))
	if err != nil {
		logger.Error("user", "unblock user marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user unblocked", "user_id", state.UserID, "blocker_id", creds.UserID)

	return stateProto, nil
}

func (c *BloomClient) GetBlockedUsers(token *CancelToken) ([]byte, error) {
	logger.Info("user", "loading blocked users")

	users, err := c.userManager.GetBlocked(token.context())
	if err != nil {
		logger.Error("user", "blocked users load failed", "error", err)
		return nil, err
	}
	if users == nil {
		users = []domain.User{}
	}

	userIDs := make([]string, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID)
		users[i].IsBlocked = true
	}
	if err := c.database.SyncBlockedUsers(userIDs); err != nil {
		logger.Warn("user", "blocked users sync failed", "error", err)
	}
	c.notifyChatsUpdatedLocal()

	usersProto, err := protocol.Marshal(mappers.MapUserListToProto(users))
	if err != nil {
		logger.Error("user", "blocked users marshal failed", "error", err)
		return nil, err
	}

	logger.Success("user", "blocked users loaded", "count", len(users))

	return usersProto, nil
}

func (c *BloomClient) IsUserBlocked(token *CancelToken, userID string) ([]byte, error) {
	logger.Info("user", "loading user block state", "user_id", userID)

	if userID == "" {
		logger.Warn("user", "user block state ignored", "reason", "user id is empty")
		return protocol.Marshal(mappers.MapUserBlockStateToProto(&domain.UserBlockState{UserID: userID}))
	}

	if err := c.syncRemoteBlockedUsers(token.context()); err != nil {
		logger.Warn("user", "blocked users sync failed", "user_id", userID, "error", err)
	}
	c.notifyChatsUpdatedLocal()

	blocked, err := c.database.IsUserBlocked(userID)
	if err != nil {
		logger.Error("user", "user block state load failed", "user_id", userID, "error", err)
		return nil, err
	}

	stateProto, err := protocol.Marshal(mappers.MapUserBlockStateToProto(&domain.UserBlockState{UserID: userID, IsBlocked: blocked}))
	if err != nil {
		logger.Error("user", "user block state marshal failed", "user_id", userID, "error", err)
		return nil, err
	}

	logger.Success("user", "user block state loaded", "user_id", userID, "is_blocked", blocked)

	return stateProto, nil
}

func (c *BloomClient) DeleteAccount(token *CancelToken) error {
	logger.Info("user", "deleting account")

	if _, err := c.getCredentials(); err != nil {
		logger.Error("user", "delete account failed", "error", err)
		return err
	}

	if err := c.userManager.Delete(token.context()); err != nil {
		logger.Error("user", "delete account failed", "error", err)
		return err
	}

	c.ClearCredentials()

	logger.Success("user", "account deleted")

	return nil
}
