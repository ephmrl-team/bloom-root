package websocket

import (
	"context"
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
	gorillaws "github.com/gorilla/websocket"
)

type WebSocketClient struct {
	runtime *core.Runtime

	wsConnected        bool
	wsMu               sync.Mutex
	wsConn             *gorillaws.Conn
	wsConnMu           sync.Mutex
	wsWriteMu          sync.Mutex
	wsCancel           context.CancelFunc
	wsDone             chan struct{}
	wsCancelMu         sync.Mutex
	wsHasConnected     bool
	wsGeneration       uint64
	wsNotifyMu         sync.Mutex
	connectionListener core.ConnectionListener
	reconnectListener  core.ReconnectListener
	listenerMu         sync.RWMutex
}

func NewWebSocketClient(runtime *core.Runtime) *WebSocketClient {
	return &WebSocketClient{runtime: runtime}
}
