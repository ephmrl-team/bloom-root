package websocket

import (
	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (c *WebSocketClient) IsWebSocketConnected() bool {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()

	return c.wsConnected
}

func (c *WebSocketClient) notifyConnectionState(connected bool) {
	c.listenerMu.RLock()
	connectionListener := c.connectionListener
	c.listenerMu.RUnlock()

	if connectionListener == nil {
		return
	}

	if connected {
		connectionListener.OnConnected()
		return
	}

	connectionListener.OnDisconnected()
}

func (c *WebSocketClient) RegisterConnectionListener(listener core.ConnectionListener) {
	c.listenerMu.Lock()
	c.connectionListener = listener
	c.listenerMu.Unlock()

	logger.Info("websocket", "connection listener registered")
}

func (c *WebSocketClient) UnregisterConnectionListener() {
	c.listenerMu.Lock()
	c.connectionListener = nil
	c.listenerMu.Unlock()

	logger.Info("websocket", "connection listener unregistered")
}

func (c *WebSocketClient) notifyReconnect() {
	c.listenerMu.RLock()
	reconnectListener := c.reconnectListener
	c.listenerMu.RUnlock()

	if reconnectListener != nil {
		reconnectListener.OnReconnect()
	}
}

func (c *WebSocketClient) RegisterReconnectListener(listener core.ReconnectListener) {
	c.listenerMu.Lock()
	c.reconnectListener = listener
	c.listenerMu.Unlock()

	logger.Info("websocket", "reconnect listener registered")
}

func (c *WebSocketClient) UnregisterReconnectListener() {
	c.listenerMu.Lock()
	c.reconnectListener = nil
	c.listenerMu.Unlock()

	logger.Info("websocket", "reconnect listener unregistered")
}
