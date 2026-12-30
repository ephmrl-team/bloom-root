package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	bloomcrypto "github.com/ephmrl-team/bloom-root/crypto"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/mediautil"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) GetGlobalWallpaper(token *core.CancelToken) ([]byte, error) {
	creds, err := c.runtime.Session.LoadMediaCredentials()
	if err != nil {
		logger.Error("user", "global wallpaper load failed", "error", err)
		return nil, err
	}
	defer bloomcrypto.Zero(creds.MasterKey)

	event, err := c.runtime.UserManager.GetWallpaper(token.Context())
	if err != nil {
		logger.Error("user", "global wallpaper load failed", "error", err)
		return nil, err
	}
	state := &domain.ChatWallpaperState{
		Scope:     domain.WallpaperScopeGlobal,
		UpdatedAt: event.UpdatedAt,
		Cleared:   event.Cleared,
	}
	if !event.Cleared {
		state.Payload = event.Payload
	}
	c.runtime.Chat.ApplyGlobalWallpaperState(state)
	if event.Cleared || event.Payload == "" {
		return protocol.Marshal(&protocol.ChatWallpaper{})
	}
	wallpaper := &domain.ChatWallpaper{Payload: event.Payload}
	attachment, err := mediautil.DecryptWallpaper(creds.MasterKey, 0, domain.WallpaperScopeGlobal, creds.UserID, event.Payload)
	if err != nil {
		logger.Warn("user", "global wallpaper decrypt failed", "error", err)
	} else {
		wallpaper.Attachment = attachment
		if err := c.runtime.Database.SaveMediaKeys(map[string]string{attachment.ID: attachment.FileKey}); err != nil {
			logger.Warn("user", "global wallpaper media key save failed", "error", err)
		}
	}
	return protocol.Marshal(mappers.MapChatWallpaperToProto(wallpaper))
}
