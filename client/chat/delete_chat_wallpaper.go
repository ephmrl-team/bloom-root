package chat

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
)

func (c *ChatClient) DeleteChatWallpaper(token *core.CancelToken, chatID int, scope string) ([]byte, error) {
	if chatID <= 0 {
		return nil, domain.ErrInvalidChat
	}
	if scope != domain.WallpaperScopeShared && scope != domain.WallpaperScopeLocal {
		return nil, domain.ErrInvalidMedia
	}
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		return nil, err
	}
	event, err := c.runtime.ChatManager.DeleteWallpaper(token.Context(), chatID, scope)
	if err != nil {
		return nil, err
	}
	return c.applyWallpaperState(chatID, scope, "", event.UpdatedAt, true)
}
