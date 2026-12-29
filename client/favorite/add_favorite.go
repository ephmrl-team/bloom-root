package favorite

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func (c *FavoriteClient) AddFavorite(token *core.CancelToken, messageID int) ([]byte, error) {
	if messageID <= 0 {
		return nil, domain.ErrFavoriteMessageNotFound
	}

	logger.Info("favorite", "adding favorite", "source_message_id", messageID)

	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("favorite", "favorite add failed", "source_message_id", messageID, "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	c.mu.Lock()
	defer c.mu.Unlock()

	existing, err := c.runtime.Database.GetFavoriteBySourceMessage(messageID)
	if err != nil {
		logger.Error("favorite", "favorite add failed", "source_message_id", messageID, "error", err)
		return nil, err
	}
	if existing != nil {
		snapshot, err := c.decryptFavorite(creds, existing)
		if err != nil {
			logger.Error("favorite", "favorite decrypt failed", "favorite_id", existing.ID, "error", err)
			return nil, err
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			logger.Error("favorite", "favorite marshal failed", "favorite_id", existing.ID, "error", err)
			return nil, err
		}
		logger.Info("favorite", "favorite already exists", "favorite_id", existing.ID, "source_message_id", messageID)
		return data, nil
	}

	message, err := c.runtime.Database.GetMessage(messageID)
	if err != nil {
		logger.Error("favorite", "favorite source load failed", "source_message_id", messageID, "error", err)
		return nil, err
	}
	if message == nil {
		logger.Warn("favorite", "favorite source not found", "source_message_id", messageID)
		return nil, domain.ErrFavoriteMessageNotFound
	}

	snapshot, err := c.buildFavoriteSnapshot(token.Context(), creds, message)
	if err != nil {
		logger.Error("favorite", "favorite snapshot build failed", "source_message_id", messageID, "error", err)
		return nil, err
	}

	row, err := c.runtime.FavoriteManager.Create(token.Context(), creds, message.ID, message.ChatID, snapshot)
	if err != nil {
		logger.Error("favorite", "favorite create failed", "source_message_id", messageID, "error", err)
		return nil, err
	}

	saved, err := c.decryptFavorite(creds, row)
	if err != nil {
		logger.Error("favorite", "favorite decrypt failed", "favorite_id", row.ID, "error", err)
		return nil, err
	}
	if err := c.runtime.Database.SaveFavorite(row); err != nil {
		logger.Error("favorite", "favorite save failed", "favorite_id", row.ID, "error", err)
		return nil, err
	}

	data, err := json.Marshal(saved)
	if err != nil {
		logger.Error("favorite", "favorite marshal failed", "favorite_id", row.ID, "error", err)
		return nil, err
	}

	logger.Success("favorite", "favorite added", "favorite_id", row.ID, "source_message_id", messageID)

	return data, nil
}

func (c *FavoriteClient) buildFavoriteSnapshot(ctx context.Context, creds *domain.SavedCredentials, message *domain.Message) (*domain.FavoriteSnapshot, error) {
	if message == nil {
		return nil, domain.ErrFavoriteMessageNotFound
	}

	favoriteMessage := c.favoriteMessageFromMessage(message)
	snapshot := &domain.FavoriteSnapshot{
		SchemaVersion: domain.FavoriteSchemaVersion,
		SavedAt:       time.Now().UTC(),
		Source: domain.FavoriteSource{
			MessageID:       message.ID,
			ChatID:          message.ChatID,
			AuthorID:        message.AuthorID,
			ClientMessageID: message.ClientMessageID,
			CreatedAt:       favoriteMessage.CreatedAt,
			Timestamp:       favoriteMessage.Timestamp,
		},
		Author:  c.resolveFavoriteProfile(ctx, message.AuthorID),
		Chat:    c.resolveFavoriteChat(ctx, creds, message.ChatID),
		Message: favoriteMessage,
	}

	if message.ReplyToMessage != nil {
		reply := &domain.Message{MessageWithDecryptedData: *message.ReplyToMessage}
		snapshot.ReplyTo = &domain.FavoriteReply{
			Message: c.favoriteMessageFromMessage(reply),
			Author:  c.resolveFavoriteProfile(ctx, message.ReplyToMessage.AuthorID),
		}
	}

	return snapshot, nil
}

func (c *FavoriteClient) favoriteMessageFromMessage(message *domain.Message) domain.FavoriteMessage {
	content, attachments, preview := mappers.DecodeMessageContent(message.Content)
	envelope, ok := mappers.ParseMediaEnvelope(message.Content)
	if !ok {
		envelope = nil
	}
	if envelope != nil {
		c.fillFavoriteMediaKeys(envelope)
	}

	createdAt := message.CreatedAt.UTC()
	timestamp := message.Timestamp
	if createdAt.IsZero() && timestamp != 0 {
		createdAt = time.UnixMilli(timestamp).UTC()
	}
	if timestamp == 0 && !createdAt.IsZero() {
		timestamp = createdAt.UnixMilli()
	}

	return domain.FavoriteMessage{
		ID:              message.ID,
		ChatID:          message.ChatID,
		AuthorID:        message.AuthorID,
		Timestamp:       timestamp,
		CreatedAt:       createdAt,
		ThreadRootID:    message.ThreadRootID,
		Thread:          message.Thread,
		ClientMessageID: message.ClientMessageID,
		Content:         content,
		Attachments:     attachments,
		Preview:         preview,
		Envelope:        envelope,
	}
}

func (c *FavoriteClient) fillFavoriteMediaKeys(envelope *domain.MediaEnvelope) {
	missing := make([]string, 0)
	for i := range envelope.Attachments {
		if envelope.Attachments[i].FileKey == "" {
			missing = append(missing, envelope.Attachments[i].ID)
		}
	}
	if envelope.Preview != nil && envelope.Preview.Image != nil && envelope.Preview.Image.FileKey == "" {
		missing = append(missing, envelope.Preview.Image.ID)
	}
	if len(missing) == 0 {
		return
	}

	keys, err := c.runtime.Database.GetMediaKeys(missing)
	if err != nil {
		logger.Warn("favorite", "favorite media keys load failed", "count", len(missing), "error", err)
		return
	}
	for i := range envelope.Attachments {
		if envelope.Attachments[i].FileKey == "" {
			envelope.Attachments[i].FileKey = keys[envelope.Attachments[i].ID]
		}
	}
	if envelope.Preview != nil && envelope.Preview.Image != nil && envelope.Preview.Image.FileKey == "" {
		envelope.Preview.Image.FileKey = keys[envelope.Preview.Image.ID]
	}
}

func (c *FavoriteClient) resolveFavoriteProfile(ctx context.Context, userID string) domain.FavoriteProfile {
	if userID == "" {
		return domain.FavoriteProfile{}
	}

	user, err := c.runtime.Database.GetUser(userID)
	if err != nil {
		logger.Warn("favorite", "favorite author load failed", "user_id", userID, "error", err)
	}
	if user == nil {
		user, err = c.runtime.User.GetOrFetchUserModel(ctx, userID)
		if err != nil {
			logger.Warn("favorite", "favorite author fetch failed", "user_id", userID, "error", err)
			user = nil
		}
	}
	if user == nil {
		return domain.FavoriteProfile{ID: userID}
	}

	return domain.FavoriteProfile{
		ID:              user.ID,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		Avatar:          user.Avatar,
		AvatarThumbhash: user.AvatarThumbhash,
	}
}

func (c *FavoriteClient) resolveFavoriteChat(ctx context.Context, creds *domain.SavedCredentials, chatID int) domain.FavoriteChat {
	result := domain.FavoriteChat{ID: chatID}
	if chatID <= 0 || creds == nil {
		return result
	}

	chat, err := c.runtime.Database.GetChat(chatID, creds.UserID)
	if err != nil {
		logger.Warn("favorite", "favorite chat local load failed", "chat_id", chatID, "error", err)
	}
	if chat == nil || chat.Type == "" {
		contextChat, fetchErr := c.runtime.Chat.GetChatContext(ctx, chatID, creds.UserID)
		if fetchErr != nil {
			logger.Warn("favorite", "favorite chat fetch failed", "chat_id", chatID, "error", fetchErr)
		} else if contextChat != nil {
			chat = contextChat
		}
	}
	if chat == nil {
		return result
	}

	result.Type = chat.Type
	result.Title = chat.Title
	if chat.Members != nil {
		result.MembersCount = len(*chat.Members)
		if result.Type == "" {
			switch result.MembersCount {
			case 2:
				result.Type = "private"
			default:
				if result.MembersCount > 2 {
					result.Type = "group"
				}
			}
		}
	}
	peer := c.runtime.Chat.GetChatOtherMember(&domain.Chat{RawChat: chat.RawChat}, creds.UserID)
	if peer != nil {
		profile := c.resolveFavoriteProfileFromUser(peer)
		result.Peer = &profile
	}

	return result
}

func (c *FavoriteClient) resolveFavoriteProfileFromUser(user *domain.User) domain.FavoriteProfile {
	if user == nil {
		return domain.FavoriteProfile{}
	}
	return domain.FavoriteProfile{
		ID:              user.ID,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		Avatar:          user.Avatar,
		AvatarThumbhash: user.AvatarThumbhash,
	}
}
