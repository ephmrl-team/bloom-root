package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/gorilla/websocket"
)

func (c *WebSocketClient) StartWebSocket(ctx context.Context, wsURL string) {
	c.startWebSocketSession(ctx, wsURL, true)
}

func (c *WebSocketClient) ReconnectWebSocket() {
	logger.Info("websocket", "websocket reconnect requested")
	c.startWebSocketSession(context.Background(), c.runtime.WSURL, false)
}

func (c *WebSocketClient) startWebSocketSession(ctx context.Context, wsURL string, resetHistory bool) {
	creds, err := c.runtime.Session.GetCredentials()
	if err != nil || creds.Token == "" {
		logger.Warn("websocket", "websocket not started", "reason", "no token")
		return
	}

	logger.Info("websocket", "websocket starting", "endpoint", strings.Split(wsURL, "?")[0])

	wsCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	c.wsCancelMu.Lock()
	c.wsMu.Lock()
	c.wsGeneration++
	generation := c.wsGeneration
	c.wsConnected = false
	if resetHistory {
		c.wsHasConnected = false
	}
	c.wsMu.Unlock()
	if c.wsCancel != nil {
		c.wsCancel()
	}
	c.wsCancel = cancel
	c.wsDone = done
	c.wsCancelMu.Unlock()

	c.applyConnectionState(generation, false)

	go func() {
		defer close(done)
		defer cancel()
		defer c.runtime.Recover("websocket")
		c.runWebSocketLoop(wsCtx, wsURL, generation)
	}()
}

func (c *WebSocketClient) runWebSocketLoop(ctx context.Context, wsURL string, generation uint64) {
	retryDelay := wsRetryMin
	firstAttempt := true

	for {
		waitDelay := time.Duration(0)
		if !firstAttempt {
			waitDelay = retryDelay
			if !waitForWebSocketRetry(ctx, waitDelay) {
				return
			}
			retryDelay = nextWebSocketRetryDelay(waitDelay)
		}
		firstAttempt = false

		if !c.isCurrentGeneration(generation) {
			return
		}

		creds, err := c.runtime.Session.GetCredentials()
		if err != nil || creds.Token == "" {
			logger.Warn("websocket", "websocket stopped", "reason", "no token")
			return
		}
		if !c.isCurrentGeneration(generation) {
			return
		}

		logger.Info("websocket", "websocket connecting", "backoff", waitDelay)
		result := c.runWebSocketAttempt(ctx, fmt.Sprintf("%s?token=%s", wsURL, creds.Token), generation)

		if ctx.Err() != nil || !c.isCurrentGeneration(generation) {
			return
		}

		if result.connected && result.duration >= wsStableConnection {
			retryDelay = wsRetryMin
		}

		attemptErr := result.err
		if attemptErr == nil {
			attemptErr = fmt.Errorf("websocket attempt ended")
		}
		logger.Warn("websocket", "websocket connection failed", "error", attemptErr, "backoff", retryDelay)
	}
}

func (c *WebSocketClient) runWebSocketAttempt(ctx context.Context, url string, generation uint64) (result webSocketAttemptResult) {
	startedAt := time.Now()
	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("websocket panic: %v", r)
			c.runtime.ReportBackgroundError(err)
			result.err = err
		}
		result.duration = time.Since(startedAt)
	}()

	result.connected, result.err = c.connectAndListen(ctx, url, generation)
	return result
}

func (c *WebSocketClient) StopWebSocket() {
	logger.Info("websocket", "websocket stopping")

	c.wsCancelMu.Lock()
	cancel := c.wsCancel
	done := c.wsDone
	c.wsCancel = nil
	c.wsDone = nil

	c.wsMu.Lock()
	c.wsGeneration++
	stopGeneration := c.wsGeneration
	c.wsConnected = false
	c.wsMu.Unlock()
	c.wsCancelMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}

	c.wsMu.Lock()
	if c.wsGeneration == stopGeneration {
		c.wsConnected = false
		c.wsHasConnected = false
	}
	c.wsMu.Unlock()

	c.runtime.Presence.ClearActiveChat()
	c.runtime.Presence.ClearChatPresence()

	logger.Info("websocket", "websocket stopped")
}

func (c *WebSocketClient) connectAndListen(ctx context.Context, url string, generation uint64) (connected bool, err error) {
	endpoint := strings.Split(url, "?")[0]

	if !c.isCurrentGeneration(generation) {
		return false, context.Canceled
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, wsDialTimeout)
	conn, _, err := c.WebsocketDialer().DialContext(dialCtx, url, nil)
	dialCancel()
	if err != nil {
		logger.Warn("websocket", "websocket dial failed", "endpoint", endpoint, "error", err)
		return false, fmt.Errorf("websocket dial error: %w", err)
	}
	defer conn.Close()

	if !c.isCurrentGeneration(generation) {
		return false, context.Canceled
	}

	c.wsConnMu.Lock()
	c.wsMu.Lock()
	current := c.wsGeneration == generation
	if current {
		c.wsConn = conn
	}
	c.wsMu.Unlock()
	c.wsConnMu.Unlock()
	if !current {
		return false, context.Canceled
	}

	defer func() {
		c.wsConnMu.Lock()
		if c.wsConn == conn {
			c.wsConn = nil
		}
		c.wsConnMu.Unlock()
	}()

	_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	defaultPingHandler := conn.PingHandler()
	conn.SetPingHandler(func(appData string) error {
		_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
		return defaultPingHandler(appData)
	})

	done := make(chan struct{})
	defer close(done)

	go func() {
		defer c.runtime.Recover("websocket-close-watcher")

		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				c.runtime.ReportBackgroundError(fmt.Errorf("websocket-ping panic: %v", r))
				_ = conn.Close()
			}
		}()

		ticker := time.NewTicker(wsPingPeriod)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteWait)); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}()

	c.runtime.Presence.RestoreActiveChat()

	stateDirty := false
	defer func() {
		if !stateDirty {
			return
		}
		logger.Info("websocket", "websocket disconnected", "endpoint", endpoint)
		c.applyConnectionState(generation, false)
	}()

	stateDirty = true
	connected = true
	reconnected, applied := c.applyConnectionState(generation, true)
	if !applied {
		connected = false
		stateDirty = false
		return false, context.Canceled
	}
	if reconnected {
		logger.Info("websocket", "websocket reconnected", "endpoint", endpoint)
	} else {
		logger.Success("websocket", "websocket connected", "endpoint", endpoint)
	}

	for {
		select {
		case <-ctx.Done():
			return connected, ctx.Err()
		default:
			_, message, err := conn.ReadMessage()
			if err != nil {
				logger.Warn("websocket", "websocket read failed", "endpoint", endpoint, "error", err)
				return connected, fmt.Errorf("websocket read error: %w", err)
			}

			_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))

			var event WsEvent
			if err := json.Unmarshal(message, &event); err != nil {
				logger.Warn("websocket", "event unmarshal failed", "endpoint", endpoint, "error", err)
				continue
			}

			switch event.Type {
			case "chat.new":
				logger.Info("websocket", "chat.new received", "endpoint", endpoint)

				var event ChatNewEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.new unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleNewChatEvent(&event)
			case "message.new":
				logger.Info("websocket", "message.new received", "endpoint", endpoint)

				var event MessageNewEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.new unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleNewMessageEvent(&event)
			case "message.seen":
				logger.Info("websocket", "message.seen received", "endpoint", endpoint)

				var event MessageSeenEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.seen unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleMessageSeenEvent(&event)
			case "message.deleted":
				logger.Info("websocket", "message.deleted received", "endpoint", endpoint)

				var event domain.MessageDeletedEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "message.deleted unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleMessageDeletedEvent(&event)
			case "chat.mute":
				logger.Info("websocket", "chat.mute received", "endpoint", endpoint)

				var event ChatMuteEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.mute unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatMuteEvent(&event)
			case "chat.pin":
				logger.Info("websocket", "chat.pin received", "endpoint", endpoint)

				var event ChatPinEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.pin unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatPinEvent(&event)
			case "chat.wallpaper":
				logger.Info("websocket", "chat.wallpaper received", "endpoint", endpoint)

				var event ChatWallpaperEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.wallpaper unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatWallpaperEvent(&event)
			case "user.wallpaper":
				logger.Info("websocket", "user.wallpaper received", "endpoint", endpoint)

				var event UserWallpaperEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "user.wallpaper unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleUserWallpaperEvent(&event)
			case "user.block":
				logger.Info("websocket", "user.block received", "endpoint", endpoint)

				var event UserBlockEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "user.block unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleUserBlockEvent(&event)
			case "chat.deleted":
				logger.Info("websocket", "chat.deleted received", "endpoint", endpoint)

				var event ChatDeletedEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "chat.deleted unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.handleChatDeletedEvent(&event)
			case "presence.update":
				logger.Info("websocket", "presence.update received", "endpoint", endpoint)

				var event core.PresenceUpdateEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "presence.update unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.runtime.Presence.HandlePresenceUpdateEvent(&event)
			case "typing.update":
				logger.Info("websocket", "typing.update received", "endpoint", endpoint)

				var event core.TypingUpdateEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "typing.update unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.runtime.Presence.HandleTypingUpdateEvent(&event)
			case "recording.update":
				logger.Info("websocket", "recording.update received", "endpoint", endpoint)

				var event core.RecordingUpdateEvent
				if err := json.Unmarshal(message, &event); err != nil {
					logger.Warn("websocket", "recording.update unmarshal failed", "endpoint", endpoint, "error", err)
					continue
				}

				c.runtime.Presence.HandleRecordingUpdateEvent(&event)
			}
		}
	}
}

func (c *WebSocketClient) isCurrentGeneration(generation uint64) bool {
	c.wsMu.Lock()
	defer c.wsMu.Unlock()

	return c.wsGeneration == generation
}

func (c *WebSocketClient) applyConnectionState(generation uint64, connected bool) (reconnected bool, applied bool) {
	c.wsNotifyMu.Lock()
	defer c.wsNotifyMu.Unlock()

	c.wsMu.Lock()
	if c.wsGeneration != generation {
		c.wsMu.Unlock()
		return false, false
	}
	if connected {
		reconnected = c.wsHasConnected
		c.wsConnected = true
		c.wsHasConnected = true
	} else {
		c.wsConnected = false
	}
	c.wsMu.Unlock()

	c.notifyConnectionState(connected)
	if connected && reconnected {
		c.notifyReconnect()
	}
	return reconnected, true
}
