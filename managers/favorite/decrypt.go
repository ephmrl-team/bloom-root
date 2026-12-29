package favorite

import (
	"encoding/base64"
	"encoding/json"

	"github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (m *FavoriteManager) Decrypt(creds *domain.SavedCredentials, favorite *domain.Favorite) (*domain.FavoriteSnapshot, error) {
	if creds == nil || favorite == nil || creds.UserID == "" || len(creds.MasterKey) != crypto.FavoriteKeySize {
		return nil, domain.ErrInvalidFavorite
	}
	if favorite.Version != domain.FavoriteVersion {
		return nil, domain.ErrInvalidFavorite
	}

	salt, err := base64.StdEncoding.DecodeString(favorite.MessageSalt)
	if err != nil || len(salt) != crypto.FavoriteSaltSize {
		return nil, domain.ErrInvalidFavorite
	}

	favoriteKey, err := crypto.UnwrapFavoriteKey(creds.MasterKey, creds.UserID, favorite.ID, favorite.MessageKeyCiphertext, favorite.MessageKeyNonce)
	if err != nil {
		return nil, domain.ErrInvalidFavorite
	}
	defer crypto.Zero(favoriteKey)

	plaintext, err := crypto.DecryptFavoritePayload(favoriteKey, salt, creds.UserID, favorite.ID, favorite.MessageCiphertext, favorite.MessageNonce)
	if err != nil {
		return nil, domain.ErrInvalidFavorite
	}
	defer crypto.Zero(plaintext)

	var snapshot domain.FavoriteSnapshot
	if err := json.Unmarshal(plaintext, &snapshot); err != nil {
		return nil, domain.ErrInvalidFavorite
	}
	if snapshot.SchemaVersion != domain.FavoriteSchemaVersion {
		return nil, domain.ErrInvalidFavorite
	}
	return &snapshot, nil
}
