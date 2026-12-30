package websocket

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) handleChatWallpaperEvent(event *ChatWallpaperEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "chat.wallpaper ignored", "reason", "invalid event")
		return
	}
	c.runtime.Chat.ApplyChatWallpaperState(&domain.ChatWallpaperState{
		ChatID:  event.ChatID,
		Scope:   event.Scope,
		Payload: event.Payload,
		Cleared: event.Cleared,
	})
	logger.Success("websocket", "chat.wallpaper applied", "chat_id", event.ChatID, "scope", event.Scope, "cleared", event.Cleared)
}
