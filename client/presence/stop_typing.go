package presence

func (c *PresenceClient) StopTyping(chatID int) error {
	return c.sendTypingEvent(chatID, false)
}
