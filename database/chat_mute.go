package database

import (
	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SetChatMuted(chatID int, isMuted bool) error {
	muted := 0
	if isMuted {
		muted = 1
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET is_muted = ?
		WHERE id = ?
	`, muted, chatID)
	if err != nil {
		logger.Error("database", "chat mute state save failed", "chat_id", chatID, "is_muted", isMuted, "error", err)
		return err
	}

	logger.Info("database", "chat mute state saved", "chat_id", chatID, "is_muted", isMuted)

	return nil
}
