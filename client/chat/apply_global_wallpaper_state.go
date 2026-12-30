package chat

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) ApplyGlobalWallpaperState(state *domain.ChatWallpaperState) {
	if state == nil {
		return
	}
	if state.Scope != "" && state.Scope != domain.WallpaperScopeGlobal {
		return
	}
	payload := state.Payload
	if state.Cleared {
		payload = ""
	}
	if err := c.runtime.Database.SetGlobalWallpaper(payload); err != nil {
		logger.Warn("chat", "global wallpaper state save failed", "error", err)
		return
	}
	c.NotifyChatsUpdated()
}
