package presence

func (c *PresenceClient) StopRecording(chatID int) error {
	return c.sendRecordingEvent(chatID, false)
}
