package chat

import (
	"os"
	"path/filepath"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func decryptChatWallpaper(wallpaper *domain.ChatWallpaper, key []byte, chatID int, scope, userID string, mediaKeys map[string]string) *domain.ChatWallpaper {
	if wallpaper == nil || wallpaper.Payload == "" {
		return nil
	}
	attachment, err := mediautil.DecryptWallpaper(key, chatID, scope, userID, wallpaper.Payload)
	if err != nil {
		logger.Warn("chat", "wallpaper decrypt failed", "chat_id", chatID, "scope", scope, "error", err)
		return &domain.ChatWallpaper{Payload: wallpaper.Payload}
	}
	mediaKeys[attachment.ID] = attachment.FileKey
	return &domain.ChatWallpaper{Payload: wallpaper.Payload, Attachment: attachment}
}

func (c *ChatClient) decryptWallpapers(chats []ChatResponse, keys map[int][]byte, masterKey []byte, userID string) {
	mediaKeys := make(map[string]string)
	for i := range chats {
		key := keys[chats[i].ID]
		if len(key) == 0 {
			continue
		}
		if chats[i].SharedWallpaper != nil {
			chats[i].SharedWallpaper = decryptChatWallpaper(chats[i].SharedWallpaper, key, chats[i].ID, domain.WallpaperScopeShared, userID, mediaKeys)
		}
		if chats[i].LocalWallpaper != nil {
			chats[i].LocalWallpaper = decryptChatWallpaper(chats[i].LocalWallpaper, masterKey, chats[i].ID, domain.WallpaperScopeLocal, userID, mediaKeys)
		}
	}
	if len(mediaKeys) == 0 {
		return
	}
	if err := c.runtime.Database.SaveMediaKeys(mediaKeys); err != nil {
		logger.Warn("chat", "wallpaper media keys save failed", "count", len(mediaKeys), "error", err)
	}
}

func writeWallpaperTemp(root string, data []byte) (string, error) {
	if root == "" {
		root = os.TempDir()
	}
	dir := filepath.Join(root, "media-tmp")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "wallpaper-*.tmp")
	if err != nil {
		return "", err
	}
	path := file.Name()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

func (c *ChatClient) applyWallpaperState(chatID int, scope, payload string, updatedAt *time.Time, cleared bool) ([]byte, error) {
	state := &domain.ChatWallpaperState{
		ChatID:    chatID,
		Scope:     scope,
		Payload:   payload,
		UpdatedAt: updatedAt,
		Cleared:   cleared,
	}
	c.ApplyChatWallpaperState(state)
	return protocol.Marshal(mappers.MapChatWallpaperStateToProto(state))
}
