package database

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) GetDraft(chatID int) (*domain.Draft, error) {
	row := d.db.QueryRow(`
		SELECT chat_id, content, updated_at
		FROM drafts
		WHERE chat_id = ?
	`, chatID)

	var draft domain.Draft
	if err := row.Scan(&draft.ChatID, &draft.Content, &draft.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "draft load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	draft.UpdatedAt = draft.UpdatedAt.UTC()

	return &draft, nil
}

func (d *Database) SaveDraft(draft *domain.Draft) error {
	if draft == nil {
		return errors.New("draft is nil")
	}

	updatedAt := draft.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	} else {
		updatedAt = updatedAt.UTC()
	}

	_, err := d.db.Exec(`
		INSERT INTO drafts (chat_id, content, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(chat_id) DO UPDATE SET
			content = excluded.content,
			updated_at = excluded.updated_at
	`, draft.ChatID, draft.Content, updatedAt)
	if err != nil {
		logger.Error("database", "draft save failed", "chat_id", draft.ChatID, "error", err)
		return err
	}

	logger.Info("database", "draft saved", "chat_id", draft.ChatID)

	return nil
}

func (d *Database) DeleteDraft(chatID int) error {
	_, err := d.db.Exec(`DELETE FROM drafts WHERE chat_id = ?`, chatID)
	if err != nil {
		logger.Error("database", "draft delete failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("database", "draft deleted", "chat_id", chatID)

	return nil
}
