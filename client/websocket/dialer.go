package websocket

import (
	"github.com/gorilla/websocket"
)

func (c *WebSocketClient) WebsocketDialer() *websocket.Dialer {
	dialer := *websocket.DefaultDialer
	dialer.NetDialContext = c.runtime.DialContext
	return &dialer
}
