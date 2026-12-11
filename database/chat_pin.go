package database

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SetChatPinned(chatID int, isPinned bool, pinnedAt *time.Time) error {
	pinned := 0
	if isPinned {
		pinned = 1
	}

	var at any
	if isPinned {
		if pinnedAt != nil {
			at = pinnedAt.UTC()
		} else {
			at = time.Now().UTC()
		}
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET is_pinned = ?,
		    pinned_at = ?
		WHERE id = ?
	`, pinned, at, chatID)
	if err != nil {
		logger.Error("database", "chat pin state save failed", "chat_id", chatID, "is_pinned", isPinned, "error", err)
		return err
	}

	logger.Info("database", "chat pin state saved", "chat_id", chatID, "is_pinned", isPinned)

	return nil
}

func (d *Database) CountPinnedChats() (int, error) {
	var count int

	err := d.db.QueryRow(`
		SELECT COUNT(*)
		FROM chats
		WHERE is_pinned = 1
	`).Scan(&count)
	if err != nil {
		logger.Error("database", "pinned chats count failed", "error", err)
		return 0, err
	}

	return count, nil
}

func (d *Database) IsChatPinned(chatID int) (bool, error) {
	var pinned int

	err := d.db.QueryRow(`
		SELECT is_pinned
		FROM chats
		WHERE id = ?
	`, chatID).Scan(&pinned)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logger.Error("database", "chat pin state load failed", "chat_id", chatID, "error", err)
		return false, err
	}

	return pinned == 1, nil
}
