package database

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

func saveMediaKeysTx(tx *sql.Tx, content []byte) {
	envelope, ok := mappers.ParseMediaEnvelope(content)
	if !ok {
		return
	}
	now := time.Now().UTC()
	for i := range envelope.Attachments {
		attachment := envelope.Attachments[i]
		if attachment.ID == "" || attachment.FileKey == "" {
			continue
		}
		if _, err := tx.Exec(`
			INSERT INTO media_keys (file_id, file_key, created_at)
			VALUES (?, ?, ?)
			ON CONFLICT(file_id) DO UPDATE SET
				file_key = excluded.file_key,
				created_at = excluded.created_at
		`, attachment.ID, attachment.FileKey, now); err != nil {
			logger.Warn("database", "media key save failed", "file_id", attachment.ID, "error", err)
		}
	}
}

func (d *Database) SaveMediaKey(fileID, fileKey string) error {
	_, err := d.db.Exec(`
		INSERT INTO media_keys (file_id, file_key, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT(file_id) DO UPDATE SET
			file_key = excluded.file_key,
			created_at = excluded.created_at
	`, fileID, fileKey, time.Now().UTC())
	if err != nil {
		logger.Error("database", "media key save failed", "file_id", fileID, "error", err)
		return err
	}

	logger.Info("database", "media key saved", "file_id", fileID)

	return nil
}

func (d *Database) GetMediaKey(fileID string) (string, error) {
	var fileKey string
	err := d.db.QueryRow(`
		SELECT file_key
		FROM media_keys
		WHERE file_id = ?
	`, fileID).Scan(&fileKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		logger.Error("database", "media key load failed", "file_id", fileID, "error", err)
		return "", err
	}
	return fileKey, nil
}

func (d *Database) DeleteMediaKey(fileID string) error {
	_, err := d.db.Exec(`
		DELETE FROM media_keys
		WHERE file_id = ?
	`, fileID)
	if err != nil {
		logger.Error("database", "media key delete failed", "file_id", fileID, "error", err)
		return err
	}
	logger.Info("database", "media key deleted", "file_id", fileID)
	return nil
}
