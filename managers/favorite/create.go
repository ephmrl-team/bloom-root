package favorite

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/google/uuid"
)

func (m *FavoriteManager) Create(ctx context.Context, creds *domain.SavedCredentials, sourceMessageID, sourceChatID int, snapshot *domain.FavoriteSnapshot) (*domain.Favorite, error) {
	if creds == nil || snapshot == nil || creds.UserID == "" || len(creds.MasterKey) != crypto.FavoriteKeySize {
		return nil, domain.ErrInvalidFavorite
	}
	if sourceMessageID <= 0 || sourceChatID <= 0 {
		return nil, domain.ErrInvalidFavorite
	}

	plaintext, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	defer crypto.Zero(plaintext)
	if len(plaintext) > domain.MaxFavoriteCiphertextSize-crypto.FavoriteTagSize {
		return nil, domain.ErrInvalidFavorite
	}

	favoriteID := uuid.NewString()
	favoriteKey, err := crypto.RandomBytes(crypto.FavoriteKeySize)
	if err != nil {
		return nil, err
	}
	defer crypto.Zero(favoriteKey)

	salt, err := crypto.RandomBytes(crypto.FavoriteSaltSize)
	if err != nil {
		return nil, err
	}
	defer crypto.Zero(salt)

	keyCiphertext, keyNonce, err := crypto.WrapFavoriteKey(creds.MasterKey, creds.UserID, favoriteID, favoriteKey)
	if err != nil {
		return nil, err
	}
	messageCiphertext, messageNonce, err := crypto.EncryptFavoritePayload(favoriteKey, salt, creds.UserID, favoriteID, plaintext)
	if err != nil {
		return nil, err
	}

	row := &domain.Favorite{
		ID:                   favoriteID,
		SourceMessageID:      sourceMessageID,
		SourceChatID:         sourceChatID,
		Version:              domain.FavoriteVersion,
		MessageCiphertext:    messageCiphertext,
		MessageNonce:         messageNonce,
		MessageSalt:          base64.StdEncoding.EncodeToString(salt),
		MessageKeyCiphertext: keyCiphertext,
		MessageKeyNonce:      keyNonce,
	}
	return m.favoriteClient.Create(ctx, row)
}
