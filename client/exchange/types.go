package exchange

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
)

const exchangeTimeout = 5 * time.Minute

type exchangeEvent struct {
	Type   string `json:"type"`
	UserID string `json:"user_id"`
}

type exchangeInit struct {
	Type   string `json:"type"`
	UserID string `json:"user_id"`
	domain.PublicKeys
}

type exchangeHandshake struct {
	Type             string `json:"type"`
	UserID           string `json:"user_id"`
	domain.Handshake `json:"handshake"`
}

type exchangeMessage struct {
	Type       string `json:"type"`
	UserID     string `json:"user_id"`
	Version    string `json:"version"`
	Ciphertext string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
	Salt       string `json:"salt"`
}

type exchangeError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func validateExchangeType(exchangeType string) error {
	if exchangeType != "push" && exchangeType != "pull" {
		return fmt.Errorf("invalid exchange type: %s", exchangeType)
	}

	return nil
}

func exchangeContextError(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w after %s", domain.ErrExchangeTimeout, exchangeTimeout)
	}

	return ctx.Err()
}
