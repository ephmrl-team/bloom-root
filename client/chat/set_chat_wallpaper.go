package chat

import (
	"os"
	"strings"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/mediautil"
)

func (c *ChatClient) SetChatWallpaper(token *core.CancelToken, chatID int, scope, imagePath string) ([]byte, error) {
	if chatID <= 0 {
		return nil, domain.ErrInvalidChat
	}
	if scope != domain.WallpaperScopeShared && scope != domain.WallpaperScopeLocal {
		return nil, domain.ErrInvalidMedia
	}
	sourcePath := strings.TrimSpace(imagePath)
	if sourcePath == "" {
		return nil, domain.ErrInvalidMedia
	}
	ctx := token.Context()
	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)
	chat, err := c.runtime.Chat.GetChatContext(ctx, chatID, creds.UserID)
	if err != nil {
		return nil, err
	}
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return nil, err
	}
	compressed, mimeType, err := mediautil.CompressImage(source, mediautil.WallpaperMaxSide, mediautil.WallpaperQuality)
	if err != nil {
		return nil, err
	}
	tempPath, err := mediautil.WriteWallpaperTemp(c.runtime.StoragePath, compressed)
	if err != nil {
		return nil, err
	}
	defer os.Remove(tempPath)
	uploaded, err := c.runtime.Media.UploadMediaWithResult(ctx, creds, &domain.MediaUploadInput{
		Path:     tempPath,
		Name:     "wallpaper.webp",
		MimeType: mimeType,
		Kind:     domain.MediaKindImage,
	})
	if err != nil {
		return nil, err
	}
	if uploaded == nil || uploaded.Attachment == nil || uploaded.UploadID <= 0 {
		return nil, domain.ErrInvalidMedia
	}
	keyValue, err := c.runtime.Database.GetMediaKey(uploaded.Attachment.ID)
	if err != nil {
		return nil, err
	}
	key := chat.ChatKey
	if scope == domain.WallpaperScopeLocal {
		key = creds.MasterKey
	}
	payload, err := mediautil.EncryptWallpaper(key, chatID, scope, creds.UserID, domain.MediaEnvelopeAttachment{
		MediaAttachment: *uploaded.Attachment,
		FileKey:         keyValue,
	})
	if err != nil {
		return nil, err
	}
	event, err := c.runtime.ChatManager.SetWallpaper(ctx, chatID, scope, payload, uploaded.UploadID)
	if err != nil {
		return nil, err
	}
	return c.applyWallpaperState(chatID, scope, payload, event.UpdatedAt, false)
}
