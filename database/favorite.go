package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

const favoriteColumns = `id, source_message_id, source_chat_id, version, message_ciphertext, message_nonce, message_salt, message_key_ciphertext, message_key_nonce, created_at`

const favoriteUpsertQuery = `
	INSERT INTO favorite_messages (
		id, source_message_id, source_chat_id, version,
		message_ciphertext, message_nonce, message_salt,
		message_key_ciphertext, message_key_nonce, created_at
	)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		source_message_id = excluded.source_message_id,
		source_chat_id = excluded.source_chat_id,
		version = excluded.version,
		message_ciphertext = excluded.message_ciphertext,
		message_nonce = excluded.message_nonce,
		message_salt = excluded.message_salt,
		message_key_ciphertext = excluded.message_key_ciphertext,
		message_key_nonce = excluded.message_key_nonce,
		created_at = excluded.created_at
`

type favoriteScanner interface {
	Scan(dest ...any) error
}

func favoriteCreatedAt(favorite *domain.Favorite) time.Time {
	if favorite.CreatedAt.IsZero() {
		return time.Now().UTC()
	}
	return favorite.CreatedAt.UTC()
}

func scanFavorite(scanner favoriteScanner) (*domain.Favorite, error) {
	var favorite domain.Favorite
	if err := scanner.Scan(
		&favorite.ID,
		&favorite.SourceMessageID,
		&favorite.SourceChatID,
		&favorite.Version,
		&favorite.MessageCiphertext,
		&favorite.MessageNonce,
		&favorite.MessageSalt,
		&favorite.MessageKeyCiphertext,
		&favorite.MessageKeyNonce,
		&favorite.CreatedAt,
	); err != nil {
		return nil, err
	}
	favorite.CreatedAt = favorite.CreatedAt.UTC()
	return &favorite, nil
}

func execFavoriteUpsert(stmt *sql.Stmt, favorite *domain.Favorite) error {
	_, err := stmt.Exec(
		favorite.ID,
		favorite.SourceMessageID,
		favorite.SourceChatID,
		favorite.Version,
		favorite.MessageCiphertext,
		favorite.MessageNonce,
		favorite.MessageSalt,
		favorite.MessageKeyCiphertext,
		favorite.MessageKeyNonce,
		favoriteCreatedAt(favorite),
	)
	return err
}

func (d *Database) SaveFavorite(favorite *domain.Favorite) error {
	if favorite == nil {
		return fmt.Errorf("favorite is nil")
	}
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "favorite transaction failed", "favorite_id", favorite.ID, "error", err)
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM favorite_messages WHERE source_message_id = ? AND id != ?`, favorite.SourceMessageID, favorite.ID); err != nil {
		logger.Error("database", "favorite source cleanup failed", "favorite_id", favorite.ID, "error", err)
		return err
	}
	if _, err := tx.Exec(favoriteUpsertQuery,
		favorite.ID,
		favorite.SourceMessageID,
		favorite.SourceChatID,
		favorite.Version,
		favorite.MessageCiphertext,
		favorite.MessageNonce,
		favorite.MessageSalt,
		favorite.MessageKeyCiphertext,
		favorite.MessageKeyNonce,
		favoriteCreatedAt(favorite),
	); err != nil {
		logger.Error("database", "favorite save failed", "favorite_id", favorite.ID, "error", err)
		return err
	}
	if err := tx.Commit(); err != nil {
		logger.Error("database", "favorite commit failed", "favorite_id", favorite.ID, "error", err)
		return err
	}
	logger.Info("database", "favorite saved", "favorite_id", favorite.ID, "source_message_id", favorite.SourceMessageID)
	return nil
}

func (d *Database) SaveFavorites(favorites []domain.Favorite) error {
	if len(favorites) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "favorites transaction failed", "count", len(favorites), "error", err)
		return err
	}
	defer tx.Rollback()

	placeholders := make([]string, len(favorites))
	args := make([]any, len(favorites))
	for i := range favorites {
		placeholders[i] = "?"
		args[i] = favorites[i].SourceMessageID
	}
	if _, err := tx.Exec(`DELETE FROM favorite_messages WHERE source_message_id IN (`+strings.Join(placeholders, ",")+`)`, args...); err != nil {
		logger.Error("database", "favorites source cleanup failed", "count", len(favorites), "error", err)
		return err
	}

	stmt, err := tx.Prepare(favoriteUpsertQuery)
	if err != nil {
		logger.Error("database", "favorites prepare failed", "error", err)
		return err
	}
	defer stmt.Close()

	for i := range favorites {
		if err := execFavoriteUpsert(stmt, &favorites[i]); err != nil {
			logger.Error("database", "favorite save failed", "favorite_id", favorites[i].ID, "error", err)
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		logger.Error("database", "favorites commit failed", "count", len(favorites), "error", err)
		return err
	}
	logger.Info("database", "favorites saved", "count", len(favorites))
	return nil
}

func (d *Database) ReplaceFavorites(favorites []domain.Favorite) error {
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "favorites replace transaction failed", "count", len(favorites), "error", err)
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM favorite_messages`); err != nil {
		logger.Error("database", "favorites clear failed", "error", err)
		return err
	}
	if len(favorites) > 0 {
		stmt, err := tx.Prepare(favoriteUpsertQuery)
		if err != nil {
			logger.Error("database", "favorites prepare failed", "error", err)
			return err
		}
		defer stmt.Close()

		for i := range favorites {
			if err := execFavoriteUpsert(stmt, &favorites[i]); err != nil {
				logger.Error("database", "favorite save failed", "favorite_id", favorites[i].ID, "error", err)
				return err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		logger.Error("database", "favorites replace commit failed", "count", len(favorites), "error", err)
		return err
	}
	logger.Info("database", "favorites replaced", "count", len(favorites))
	return nil
}

func (d *Database) GetFavoriteByID(favoriteID string) (*domain.Favorite, error) {
	row := d.db.QueryRow(`SELECT `+favoriteColumns+` FROM favorite_messages WHERE id = ?`, favoriteID)
	favorite, err := scanFavorite(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		logger.Error("database", "favorite load failed", "favorite_id", favoriteID, "error", err)
		return nil, err
	}
	return favorite, nil
}

func (d *Database) GetFavoriteBySourceMessage(messageID int) (*domain.Favorite, error) {
	row := d.db.QueryRow(`SELECT `+favoriteColumns+` FROM favorite_messages WHERE source_message_id = ?`, messageID)
	favorite, err := scanFavorite(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		logger.Error("database", "favorite load failed", "source_message_id", messageID, "error", err)
		return nil, err
	}
	return favorite, nil
}

func (d *Database) GetFavorites() ([]domain.Favorite, error) {
	rows, err := d.db.Query(`SELECT ` + favoriteColumns + ` FROM favorite_messages ORDER BY created_at DESC, id DESC`)
	if err != nil {
		logger.Error("database", "favorites load failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	favorites := make([]domain.Favorite, 0)
	for rows.Next() {
		favorite, err := scanFavorite(rows)
		if err != nil {
			logger.Error("database", "favorite scan failed", "error", err)
			return nil, err
		}
		favorites = append(favorites, *favorite)
	}
	if err := rows.Err(); err != nil {
		logger.Error("database", "favorites read failed", "error", err)
		return nil, err
	}
	return favorites, nil
}

func (d *Database) DeleteFavorite(favoriteID string) error {
	if _, err := d.db.Exec(`DELETE FROM favorite_messages WHERE id = ?`, favoriteID); err != nil {
		logger.Error("database", "favorite delete failed", "favorite_id", favoriteID, "error", err)
		return err
	}
	logger.Info("database", "favorite deleted", "favorite_id", favoriteID)
	return nil
}

func (d *Database) IsFavorite(messageID int) (bool, error) {
	var exists bool
	if err := d.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM favorite_messages WHERE source_message_id = ?)`, messageID).Scan(&exists); err != nil {
		logger.Error("database", "favorite check failed", "source_message_id", messageID, "error", err)
		return false, err
	}
	return exists, nil
}
