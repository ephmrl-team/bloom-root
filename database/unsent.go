package database

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SaveUnsentMessage(message *domain.UnsentMessage) error {
	if message == nil {
		return errors.New("unsent message is nil")
	}

	createdAt := message.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	} else {
		createdAt = createdAt.UTC()
	}

	_, err := d.db.Exec(`
		INSERT INTO unsent_messages (
			chat_id,
			reply_to,
			content,
			client_message_id,
			created_at
		)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(client_message_id) DO UPDATE SET
			chat_id = excluded.chat_id,
			reply_to = excluded.reply_to,
			content = excluded.content
	`,
		message.ChatID,
		message.ReplyTo,
		message.Content,
		message.ClientMessageID,
		createdAt,
	)
	if err != nil {
		logger.Error("database", "unsent message save failed", "chat_id", message.ChatID, "error", err)
		return err
	}

	logger.Info("database", "unsent message saved", "chat_id", message.ChatID)

	return nil
}

func (d *Database) GetUnsentMessage(id int64) (*domain.UnsentMessage, error) {
	row := d.db.QueryRow(`
		SELECT id, chat_id, reply_to, content, client_message_id, created_at
		FROM unsent_messages
		WHERE id = ?
	`, id)

	var message domain.UnsentMessage
	if err := row.Scan(
		&message.ID,
		&message.ChatID,
		&message.ReplyTo,
		&message.Content,
		&message.ClientMessageID,
		&message.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "unsent message load failed", "id", id, "error", err)
		return nil, err
	}

	message.CreatedAt = message.CreatedAt.UTC()
	message.Timestamp = message.CreatedAt.UnixMilli()

	return &message, nil
}

func (d *Database) GetUnsentMessages(chatID int) ([]domain.UnsentMessage, error) {
	query := `
		SELECT id, chat_id, reply_to, content, client_message_id, created_at
		FROM unsent_messages
	`
	var args []any
	if chatID > 0 {
		query += ` WHERE chat_id = ?`
		args = append(args, chatID)
	}
	query += ` ORDER BY id ASC`

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "unsent messages load failed", "chat_id", chatID, "error", err)
		return nil, err
	}
	defer rows.Close()

	var messages []domain.UnsentMessage
	for rows.Next() {
		var message domain.UnsentMessage
		if err := rows.Scan(
			&message.ID,
			&message.ChatID,
			&message.ReplyTo,
			&message.Content,
			&message.ClientMessageID,
			&message.CreatedAt,
		); err != nil {
			logger.Error("database", "unsent message scan failed", "chat_id", chatID, "error", err)
			return nil, err
		}
		message.CreatedAt = message.CreatedAt.UTC()
		message.Timestamp = message.CreatedAt.UnixMilli()
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		logger.Error("database", "unsent messages read failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	logger.Info("database", "unsent messages loaded", "chat_id", chatID, "count", len(messages))

	return messages, nil
}

func (d *Database) DeleteUnsentMessage(id int64) error {
	_, err := d.db.Exec(`DELETE FROM unsent_messages WHERE id = ?`, id)
	if err != nil {
		logger.Error("database", "unsent message delete failed", "id", id, "error", err)
		return err
	}

	logger.Info("database", "unsent message deleted", "id", id)

	return nil
}

func (d *Database) DeleteUnsentMessageByClientID(clientMessageID string) error {
	if clientMessageID == "" {
		return nil
	}

	_, err := d.db.Exec(`DELETE FROM unsent_messages WHERE client_message_id = ?`, clientMessageID)
	if err != nil {
		logger.Error("database", "unsent message delete failed", "error", err)
		return err
	}

	logger.Info("database", "unsent message deleted by client id")

	return nil
}

func (d *Database) HasUnsentMessages(chatID int) (bool, error) {
	if d == nil || d.db == nil {
		return false, errors.New("database is not initialized")
	}

	var exists bool
	err := d.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM unsent_messages WHERE chat_id = ?)`, chatID).Scan(&exists)
	if err != nil {
		logger.Error("database", "unsent messages lookup failed", "chat_id", chatID, "error", err)
		return false, err
	}

	return exists, nil
}
