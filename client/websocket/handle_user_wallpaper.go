package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleUserWallpaperEvent(event *UserWallpaperEvent) {
	if event == nil {
		logger.Warn("websocket", "user.wallpaper ignored", "reason", "invalid event")
		return
	}
	if event.Scope == "" {
		event.Scope = domain.WallpaperScopeGlobal
	}
	c.runtime.Chat.ApplyGlobalWallpaperState(event)
	logger.Success("websocket", "user.wallpaper applied", "cleared", event.Cleared)
}
