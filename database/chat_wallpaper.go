package database

import (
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
