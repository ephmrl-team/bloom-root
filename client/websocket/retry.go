package websocket

import (
	"context"
	"time"
)

func waitForWebSocketRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextWebSocketRetryDelay(current time.Duration) time.Duration {
	if current >= wsRetryMax {
		return wsRetryMax
	}
	next := current * 2
	if next > wsRetryMax {
		return wsRetryMax
	}
	return next
}
