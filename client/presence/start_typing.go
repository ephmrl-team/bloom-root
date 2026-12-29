package presence

func (c *PresenceClient) StartTyping(chatID int) error {
	return c.sendTypingEvent(chatID, true)
}
