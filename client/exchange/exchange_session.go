package exchange

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/ephmrl-team/bloom-root/client/core"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/protocol"
	"github.com/gorilla/websocket"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

func (c *ExchangeClient) sendExchangeEvent(eventType string, conn *websocket.Conn) error {
	askForHandshakeMessage := exchangeEvent{
		Type:   eventType,
		UserID: c.exchangeUserIdentity.ID,
	}

	eventBytes, err := json.Marshal(askForHandshakeMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal: %w", err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, eventBytes); err != nil {
		return fmt.Errorf("failed to send: %w", err)
	}

	return nil
}

func (c *ExchangeClient) generateExchangeSession(exchangeType string) error {
	userIdentity, secretKeys, _, _, _, _, err := identity.GenerateIdentity()
	if err != nil {
		logger.Error("exchange", "exchange identity generation failed", "type", exchangeType, "error", err)
		return err
	}

	c.exchangeMu.Lock()
	if c.exchangeSecretKeys != nil {
		c.exchangeSecretKeys.Wipe()
		c.exchangeSecretKeys = nil
	}
	c.exchangeSecretKeys = secretKeys
	c.exchangeUserIdentity = userIdentity
	c.exchangeMu.Unlock()

	logger.Success("exchange", "exchange identity generated", "type", exchangeType, "user_id", userIdentity.ID)

	return nil
}

func (c *ExchangeClient) GenerateExchangeFingerprint() string {
	c.exchangeMu.Lock()
	defer c.exchangeMu.Unlock()

	if c.exchangeUserIdentity == nil {
		return ""
	}

	fingerprintBytes := sha256.Sum256(c.exchangeUserIdentity.PublicKeys.MlKem768)
	return base64.StdEncoding.EncodeToString(fingerprintBytes[:])
}

func (c *ExchangeClient) startExchangeSession(ctx context.Context, exchangeType string) (string, string, error) {
	logger.Info("exchange", "exchange session starting", "type", exchangeType)

	roomID, err := c.runtime.ExchangeManager.StartSession(ctx)
	if err != nil {
		logger.Error("exchange", "exchange session start failed", "type", exchangeType, "error", err)
		return "", "", err
	}

	if err := c.generateExchangeSession(exchangeType); err != nil {
		logger.Error("exchange", "exchange session identity failed", "type", exchangeType, "room_id", roomID, "error", err)
		return "", "", err
	}

	fingerprint := c.GenerateExchangeFingerprint()

	logger.Success("exchange", "exchange session started", "type", exchangeType, "room_id", roomID, "fingerprint", fingerprint)

	return roomID, fingerprint, nil
}

func (c *ExchangeClient) StartExchangeSession(token *core.CancelToken, exchangeType string) ([]byte, error) {
	if err := validateExchangeType(exchangeType); err != nil {
		logger.Error("exchange", "exchange session type is invalid", "type", exchangeType, "error", err)
		return nil, err
	}

	roomID, fingerprint, err := c.startExchangeSession(token.Context(), exchangeType)
	if err != nil {
		return nil, err
	}

	return protocol.Marshal(&protocol.ExchangeSession{
		RoomId:      roomID,
		Fingerprint: fingerprint,
	})
}

func (c *ExchangeClient) CancelExchange() {
	c.exchangeMu.Lock()
	defer c.exchangeMu.Unlock()
	if c.exchangeCancel != nil {
		c.exchangeCancel()
		c.exchangeCancel = nil
		logger.Info("exchange", "exchange cancelled")
	}
}
