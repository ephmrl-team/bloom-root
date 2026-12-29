package presence

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PresenceClient) HandleTypingUpdateEvent(event *core.TypingUpdateEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "typing.update ignored", "reason", "invalid event")
		return
	}

	typingProto, err := protocol.Marshal(&protocol.TypingUpdateEvent{
		Type:     event.Type,
		ChatId:   int64(event.ChatID),
		UserId:   event.UserID,
		IsTyping: event.IsTyping,
	})
	if err != nil {
		logger.Error("websocket", "typing.update marshal failed", "chat_id", event.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	typingListener := c.typingListener
	c.listenerMu.RUnlock()

	if typingListener != nil {
		typingListener.OnTypingUpdated(typingProto)
	}

	logger.Success("websocket", "typing.update applied", "chat_id", event.ChatID, "user_id", event.UserID, "is_typing", event.IsTyping)
}
