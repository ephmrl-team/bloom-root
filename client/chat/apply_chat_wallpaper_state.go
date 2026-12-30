package chat

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *ChatClient) ApplyChatWallpaperState(state *domain.ChatWallpaperState) {
	if state == nil || state.ChatID == 0 {
		return
	}
	if state.Scope != domain.WallpaperScopeShared && state.Scope != domain.WallpaperScopeLocal {
		return
	}
	payload := state.Payload
	if state.Cleared {
		payload = ""
	}
	if err := c.runtime.Database.SetChatWallpaper(state.ChatID, state.Scope, payload); err != nil {
		logger.Warn("chat", "chat wallpaper state save failed", "chat_id", state.ChatID, "scope", state.Scope, "error", err)
		return
	}
	c.NotifyChatsUpdated()
}
