package presence

func (c *PresenceClient) StartRecording(chatID int) error {
	return c.sendRecordingEvent(chatID, true)
}
