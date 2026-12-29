package websocket

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/gorilla/websocket"
)

func (c *WebSocketClient) SendChatEvent(eventType string, chatID int) error {
	eventBytes, err := json.Marshal(struct {
		Type   string `json:"type"`
		ChatID int    `json:"chat_id"`
	}{
		Type:   eventType,
		ChatID: chatID,
	})
	if err != nil {
		return err
	}

	c.wsConnMu.Lock()
	conn := c.wsConn
	c.wsConnMu.Unlock()
	if conn == nil {
		logger.Warn("websocket", "chat event deferred", "type", eventType, "chat_id", chatID, "reason", "not connected")
		return nil
	}

	c.wsWriteMu.Lock()
	defer c.wsWriteMu.Unlock()
	if err := conn.SetWriteDeadline(time.Now().Add(wsWriteWait)); err != nil {
		return fmt.Errorf("websocket write deadline: %w", err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, eventBytes); err != nil {
		return fmt.Errorf("websocket write error: %w", err)
	}
	logger.Info("websocket", "chat event sent", "type", eventType, "chat_id", chatID)
	return nil
}
