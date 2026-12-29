package presence

import (
	"fmt"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *PresenceClient) sendRecordingEvent(chatID int, isRecording bool) error {
	if _, err := c.runtime.Session.GetCredentials(); err != nil {
		logger.Error("recording", "recording event failed", "chat_id", chatID, "is_recording", isRecording, "error", err)
		return err
	}

	if chatID <= 0 {
		logger.Warn("recording", "recording event failed", "reason", "invalid chat id", "chat_id", chatID)
		return fmt.Errorf("%w: chat id must be positive", domain.ErrInvalidChat)
	}

	eventType := "recording.stop"
	if isRecording {
		eventType = "recording.start"
	}

	if err := c.runtime.WebSocket.SendChatEvent(eventType, chatID); err != nil {
		logger.Error("recording", "recording event failed", "chat_id", chatID, "is_recording", isRecording, "error", err)
		return err
	}

	logger.Info("recording", "recording event requested", "chat_id", chatID, "is_recording", isRecording)

	return nil
}
