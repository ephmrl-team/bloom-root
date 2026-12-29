package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
)

const mediaKeysBatchSize = 100

type mediaKeyEntry struct {
	fileID  string
	fileKey string
}

func saveMediaKeysTx(tx *sql.Tx, content []byte) {
	envelope, ok := mappers.ParseMediaEnvelope(content)
	if !ok {
		return
	}
	keys := make(map[string]string)
	for _, attachment := range mappers.AllEnvelopeAttachments(envelope) {
		if attachment.ID == "" || attachment.FileKey == "" {
			continue
		}
		keys[attachment.ID] = attachment.FileKey
	}
	if err := saveMediaKeysBatchTx(tx, keys, time.Now().UTC()); err != nil {
		logger.Warn("database", "media keys save failed", "count", len(keys), "error", err)
	}
}

func saveMediaKeysBatchTx(tx *sql.Tx, keys map[string]string, now time.Time) error {
	if len(keys) == 0 {
		return nil
	}
	entries := make([]mediaKeyEntry, 0, len(keys))
	for fileID, fileKey := range keys {
		entries = append(entries, mediaKeyEntry{fileID: fileID, fileKey: fileKey})
	}
	for start := 0; start < len(entries); start += mediaKeysBatchSize {
		end := start + mediaKeysBatchSize
		if end > len(entries) {
			end = len(entries)
		}
		batch := entries[start:end]

		var query strings.Builder
		query.WriteString(`INSERT INTO media_keys (file_id, file_key, created_at) VALUES `)
		args := make([]any, 0, len(batch)*3)
		for i, entry := range batch {
			if i > 0 {
				query.WriteString(", ")
			}
			query.WriteString("(?, ?, ?)")
			args = append(args, entry.fileID, entry.fileKey, now)
		}
		query.WriteString(`
			ON CONFLICT(file_id) DO UPDATE SET
				file_key = excluded.file_key,
				created_at = excluded.created_at
		`)
		if _, err := tx.Exec(query.String(), args...); err != nil {
			return err
		}
	}
	return nil
}

func (d *Database) SaveMediaKeys(keys map[string]string) error {
	filtered := make(map[string]string, len(keys))
	for fileID, fileKey := range keys {
		if fileID == "" || fileKey == "" {
			continue
		}
		filtered[fileID] = fileKey
	}
	if len(filtered) == 0 {
		return nil
	}

	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "media keys transaction failed", "count", len(filtered), "error", err)
		return err
	}
	defer tx.Rollback()

	if err := saveMediaKeysBatchTx(tx, filtered, time.Now().UTC()); err != nil {
		logger.Error("database", "media keys save failed", "count", len(filtered), "error", err)
		return err
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "media keys commit failed", "count", len(filtered), "error", err)
		return err
	}

	logger.Info("database", "media keys saved", "count", len(filtered))

	return nil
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

func (d *Database) GetMediaKeys(fileIDs []string) (map[string]string, error) {
	result := make(map[string]string)
	unique := make([]string, 0, len(fileIDs))
	seen := make(map[string]struct{}, len(fileIDs))
	for _, fileID := range fileIDs {
		if fileID == "" {
			continue
		}
		if _, ok := seen[fileID]; ok {
			continue
		}
		seen[fileID] = struct{}{}
		unique = append(unique, fileID)
	}

	for start := 0; start < len(unique); start += mediaKeysBatchSize {
		end := start + mediaKeysBatchSize
		if end > len(unique) {
			end = len(unique)
		}
		batch := unique[start:end]

		placeholders := make([]string, len(batch))
		args := make([]any, len(batch))
		for i, fileID := range batch {
			placeholders[i] = "?"
			args[i] = fileID
		}

		query := fmt.Sprintf(`
			SELECT file_id, file_key
			FROM media_keys
			WHERE file_id IN (%s)
		`, strings.Join(placeholders, ","))

		rows, err := d.db.Query(query, args...)
		if err != nil {
			logger.Error("database", "media keys load failed", "count", len(batch), "error", err)
			return nil, err
		}
		for rows.Next() {
			var fileID, fileKey string
			if err := rows.Scan(&fileID, &fileKey); err != nil {
				rows.Close()
				logger.Error("database", "media keys scan failed", "error", err)
				return nil, err
			}
			result[fileID] = fileKey
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			logger.Error("database", "media keys read failed", "error", err)
			return nil, err
		}
		rows.Close()
	}

	return result, nil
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
