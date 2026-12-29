package presence

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func (c *PresenceClient) HandleRecordingUpdateEvent(event *core.RecordingUpdateEvent) {
	if event == nil || event.ChatID == 0 {
		logger.Warn("websocket", "recording.update ignored", "reason", "invalid event")
		return
	}

	recordingProto, err := protocol.Marshal(&protocol.RecordingUpdateEvent{
		Type:        event.Type,
		ChatId:      int64(event.ChatID),
		UserId:      event.UserID,
		IsRecording: event.IsRecording,
	})
	if err != nil {
		logger.Error("websocket", "recording.update marshal failed", "chat_id", event.ChatID, "error", err)
		return
	}

	c.listenerMu.RLock()
	recordingListener := c.recordingListener
	c.listenerMu.RUnlock()

	if recordingListener != nil {
		recordingListener.OnRecordingUpdated(recordingProto)
	}

	logger.Success("websocket", "recording.update applied", "chat_id", event.ChatID, "user_id", event.UserID, "is_recording", event.IsRecording)
}
