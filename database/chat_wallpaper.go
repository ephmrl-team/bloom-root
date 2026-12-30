package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func wallpaperPayload(wallpaper *domain.ChatWallpaper) string {
	if wallpaper == nil {
		return ""
	}
	return wallpaper.Payload
}

func wallpaperFromPayload(payload string) *domain.ChatWallpaper {
	if payload == "" {
		return nil
	}
	return &domain.ChatWallpaper{Payload: payload}
}

func (d *Database) GetGlobalWallpaper() (string, error) {
	if d == nil || d.db == nil {
		return "", fmt.Errorf("database is not initialized")
	}
	var payload string
	err := d.db.QueryRow(`SELECT value FROM user_settings WHERE key = 'global_wallpaper'`).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		logger.Error("database", "global wallpaper load failed", "error", err)
		return "", err
	}
	return payload, nil
}

func (d *Database) SetGlobalWallpaper(payload string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	var err error
	if payload == "" {
		_, err = d.db.Exec(`DELETE FROM user_settings WHERE key = 'global_wallpaper'`)
	} else {
		_, err = d.db.Exec(`
			INSERT INTO user_settings (key, value)
			VALUES ('global_wallpaper', ?)
			ON CONFLICT (key) DO UPDATE SET value = excluded.value
		`, payload)
	}
	if err != nil {
		logger.Error("database", "global wallpaper save failed", "error", err)
		return err
	}
	return nil
}

func (d *Database) SetChatWallpaper(chatID int, scope, payload string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	var column string
	switch scope {
	case domain.WallpaperScopeShared:
		column = "shared_wallpaper"
	case domain.WallpaperScopeLocal:
		column = "local_wallpaper"
	default:
		return domain.ErrInvalidMedia
	}
	if _, err := d.db.Exec(`UPDATE chats SET `+column+` = ? WHERE id = ?`, payload, chatID); err != nil {
		logger.Error("database", "chat wallpaper save failed", "chat_id", chatID, "scope", scope, "error", err)
		return err
	}
	return nil
}
