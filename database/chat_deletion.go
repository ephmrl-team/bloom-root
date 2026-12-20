package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) DeleteChatForSelf(chatID int) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}

	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "chat delete transaction failed", "chat_id", chatID, "error", err)
		return err
	}
	defer tx.Rollback()

	var lastMessageID int
	if err := tx.QueryRow(`
		SELECT COALESCE(MAX(id), 0)
		FROM messages
		WHERE chat_id = ?
	`, chatID).Scan(&lastMessageID); err != nil {
		logger.Error("database", "chat delete last message lookup failed", "chat_id", chatID, "error", err)
		return err
	}

	if _, err := tx.Exec(`
		INSERT INTO chat_deletions (chat_id, last_message_id, deleted_at)
		VALUES (?, ?, ?)
		ON CONFLICT(chat_id) DO UPDATE SET
			last_message_id = MAX(chat_deletions.last_message_id, excluded.last_message_id),
			deleted_at = excluded.deleted_at
	`, chatID, lastMessageID, time.Now().UTC()); err != nil {
		logger.Error("database", "chat deletion save failed", "chat_id", chatID, "last_message_id", lastMessageID, "error", err)
		return err
	}

	if _, err := tx.Exec(`DELETE FROM drafts WHERE chat_id = ?`, chatID); err != nil {
		logger.Error("database", "chat draft delete failed", "chat_id", chatID, "error", err)
		return err
	}

	if _, err := tx.Exec(`DELETE FROM unsent_messages WHERE chat_id = ?`, chatID); err != nil {
		logger.Error("database", "chat unsent messages delete failed", "chat_id", chatID, "error", err)
		return err
	}

	if _, err := tx.Exec(`DELETE FROM chats WHERE id = ?`, chatID); err != nil {
		logger.Error("database", "chat delete failed", "chat_id", chatID, "error", err)
		return err
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "chat delete commit failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("database", "chat deleted for self", "chat_id", chatID, "last_message_id", lastMessageID)

	return nil
}

func (d *Database) ClearChatDeletion(chatID int) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if _, err := d.db.Exec(`DELETE FROM chat_deletions WHERE chat_id = ?`, chatID); err != nil {
		logger.Error("database", "chat deletion clear failed", "chat_id", chatID, "error", err)
		return err
	}

	logger.Info("database", "chat deletion cleared", "chat_id", chatID)

	return nil
}

func (d *Database) GetChatDeletionLastMessageID(chatID int) (int, bool, error) {
	if d == nil || d.db == nil {
		return 0, false, fmt.Errorf("database is not initialized")
	}

	var lastMessageID int
	err := d.db.QueryRow(`
		SELECT last_message_id
		FROM chat_deletions
		WHERE chat_id = ?
	`, chatID).Scan(&lastMessageID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		logger.Error("database", "chat deletion load failed", "chat_id", chatID, "error", err)
		return 0, false, err
	}

	return lastMessageID, true, nil
}
