package message

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/mappers"
	"github.com/google/uuid"
)

const (
	pendingSendTTL       = 10 * time.Minute
	PendingSendRetention = 24 * time.Hour
)

type inflightSend struct {
	done    chan struct{}
	message *domain.DecryptedMessageWithReply
	err     error
}

func pendingContentKey(content string) string {
	envelope, ok := mappers.ParseMediaEnvelope([]byte(content))
	if !ok {
		return content
	}
	parts := []string{envelope.Text}
	for i := range envelope.Attachments {
		parts = append(parts, envelope.Attachments[i].ID)
	}
	return strings.Join(parts, "\x00")
}

func pendingSendHash(chatID, replyTo int, content string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", chatID, replyTo, pendingContentKey(content))))
	return hex.EncodeToString(sum[:])
}

func replyToValue(replyTo *int) int {
	if replyTo == nil {
		return 0
	}

	return *replyTo
}

func (c *MessageClient) pendingClientMessageID(chatID int, replyTo *int, content string) (string, error) {
	replyToID := replyToValue(replyTo)

	pending, err := c.runtime.Database.GetPendingSend(
		chatID,
		replyToID,
		pendingSendHash(chatID, replyToID, content),
		time.Now().UTC().Add(-pendingSendTTL),
	)
	if err != nil {
		return "", err
	}
	if pending != nil {
		return pending.ClientMessageID, nil
	}

	return uuid.NewString(), nil
}

func (c *MessageClient) rememberPendingSend(chatID int, replyTo *int, content, clientMessageID string) error {
	replyToID := replyToValue(replyTo)

	return c.runtime.Database.SavePendingSend(&domain.PendingSend{
		ChatID:          chatID,
		ReplyTo:         replyToID,
		ContentHash:     pendingSendHash(chatID, replyToID, content),
		ClientMessageID: clientMessageID,
		CreatedAt:       time.Now().UTC(),
	})
}

func (c *MessageClient) forgetPendingSend(chatID int, replyTo *int, content string) error {
	replyToID := replyToValue(replyTo)

	return c.runtime.Database.DeletePendingSend(
		chatID,
		replyToID,
		pendingSendHash(chatID, replyToID, content),
	)
}
