package user

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *UserClient) DeleteGlobalWallpaper(token *core.CancelToken) ([]byte, error) {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("user", "global wallpaper delete failed", "error", err)
		return nil, err
	}
	event, err := c.runtime.UserManager.DeleteWallpaper(token.Context())
	if err != nil {
		logger.Error("user", "global wallpaper delete failed", "error", err)
		return nil, err
	}
	state := &domain.ChatWallpaperState{
		Scope:     domain.WallpaperScopeGlobal,
		UpdatedAt: event.UpdatedAt,
		Cleared:   true,
	}
	c.runtime.Chat.ApplyGlobalWallpaperState(state)
	logger.Success("user", "global wallpaper deleted")
	return protocol.Marshal(mappers.MapChatWallpaperStateToProto(state))
}
