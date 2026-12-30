package user

import (
	"os"
	"strings"

	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) SetGlobalWallpaper(token *core.CancelToken, imagePath string) ([]byte, error) {
	sourcePath := strings.TrimSpace(imagePath)
	if sourcePath == "" {
		return nil, domain.ErrInvalidMedia
	}
	ctx := token.Context()
	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("user", "global wallpaper set failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	source, err := os.ReadFile(sourcePath)
	if err != nil {
		logger.Error("user", "global wallpaper read failed", "error", err)
		return nil, err
	}
	compressed, mimeType, err := mediautil.CompressImage(source, mediautil.WallpaperMaxSide, mediautil.WallpaperQuality)
	if err != nil {
		logger.Error("user", "global wallpaper compress failed", "error", err)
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
		logger.Error("user", "global wallpaper upload failed", "error", err)
		return nil, err
	}
	if uploaded == nil || uploaded.Attachment == nil || uploaded.UploadID <= 0 {
		return nil, domain.ErrInvalidMedia
	}
	keyValue, err := c.runtime.Database.GetMediaKey(uploaded.Attachment.ID)
	if err != nil {
		logger.Error("user", "global wallpaper key load failed", "error", err)
		return nil, err
	}
	payload, err := mediautil.EncryptWallpaper(creds.MasterKey, 0, domain.WallpaperScopeGlobal, creds.UserID, domain.MediaEnvelopeAttachment{
		MediaAttachment: *uploaded.Attachment,
		FileKey:         keyValue,
	})
	if err != nil {
		logger.Error("user", "global wallpaper encrypt failed", "error", err)
		return nil, err
	}
	event, err := c.runtime.UserManager.SetWallpaper(ctx, payload, uploaded.UploadID)
	if err != nil {
		logger.Error("user", "global wallpaper set failed", "error", err)
		return nil, err
	}
	state := &domain.ChatWallpaperState{
		Scope:     domain.WallpaperScopeGlobal,
		Payload:   payload,
		UpdatedAt: event.UpdatedAt,
	}
	c.runtime.Chat.ApplyGlobalWallpaperState(state)
	logger.Success("user", "global wallpaper set")
	return protocol.Marshal(mappers.MapChatWallpaperStateToProto(state))
}
