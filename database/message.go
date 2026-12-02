package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func messageCreatedAt(message *domain.Message) time.Time {
	if !message.CreatedAt.IsZero() {
		return message.CreatedAt.UTC()
	}

	if message.Timestamp != 0 {
		return time.UnixMilli(message.Timestamp).UTC()
	}

	return time.Now().UTC()
}

func saveMessageTx(tx *sql.Tx, message *domain.Message) error {
	if message.ReplyToMessage != nil {
		message.ReplyToMessage.ChatID = message.ChatID

		replyCreatedAt := message.ReplyToMessage.CreatedAt
		if replyCreatedAt.IsZero() && message.ReplyToMessage.Timestamp != 0 {
			replyCreatedAt = time.UnixMilli(
				message.ReplyToMessage.Timestamp,
			).UTC()
		}

		_, err := tx.Exec(`
			INSERT INTO messages (
				id,
				chat_id,
				author_id,
				created_at,
				reply_to,
				nonce,
				content
			)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				chat_id = excluded.chat_id,
				author_id = excluded.author_id,
				reply_to = excluded.reply_to,
				nonce = excluded.nonce,
				content = excluded.content;
		`,
			message.ReplyToMessage.ID,
			message.ReplyToMessage.ChatID,
			message.ReplyToMessage.AuthorID,
			replyCreatedAt,
			message.ReplyToMessage.ReplyTo,
			message.ReplyToMessage.Nonce,
			message.ReplyToMessage.Content,
		)
		if err != nil {
			return err
		}
	}

	createdAt := messageCreatedAt(message)

	_, err := tx.Exec(`
		INSERT INTO messages (
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			chat_id = excluded.chat_id,
			author_id = excluded.author_id,
			reply_to = excluded.reply_to,
			nonce = excluded.nonce,
			content = excluded.content;
	`,
		message.ID,
		message.ChatID,
		message.AuthorID,
		createdAt,
		message.ReplyTo,
		message.Nonce,
		message.Content,
	)

	return err
}

func (d *Database) SaveMessage(message *domain.Message) error {
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "message transaction failed", "message_id", message.ID, "chat_id", message.ChatID, "error", err)
		return err
	}
	defer tx.Rollback()

	if err := saveMessageTx(tx, message); err != nil {
		logger.Error("database", "message save failed", "message_id", message.ID, "chat_id", message.ChatID, "error", err)
		return err
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "message commit failed", "message_id", message.ID, "chat_id", message.ChatID, "error", err)
		return err
	}

	logger.Info("database", "message saved", "message_id", message.ID, "chat_id", message.ChatID)

	return nil
}

func (d *Database) SaveMessages(messages []domain.Message) error {
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "messages transaction failed", "count", len(messages), "error", err)
		return err
	}
	defer tx.Rollback()

	var errs []error
	for i := range messages {
		msg := &messages[i]

		if err := saveMessageTx(tx, msg); err != nil {
			logger.Error("database", "message save failed", "message_id", msg.ID, "chat_id", msg.ChatID, "error", err)
			errs = append(errs, fmt.Errorf("save message %d (chat %d): %w", msg.ID, msg.ChatID, err))
		}
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "messages commit failed", "count", len(messages), "error", err)
		errs = append(errs, fmt.Errorf("commit messages: %w", err))
	} else {
		logger.Info("database", "messages saved", "count", len(messages))
	}

	return errors.Join(errs...)
}

func (d *Database) CountUnreadMessages(chatID int, userID string, lastReadMessageID int) (int, error) {
	var count int

	err := d.db.QueryRow(`
		SELECT COUNT(*)
		FROM messages
		WHERE chat_id = ?
		  AND id > ?
		  AND author_id != ?
	`, chatID, lastReadMessageID, userID).Scan(&count)
	if err != nil {
		logger.Error("database", "unread messages count failed", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "error", err)
		return 0, err
	}

	return count, nil
}

func (d *Database) GetMessage(messageID int) (*domain.Message, error) {
	row := d.db.QueryRow(`
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		FROM messages
		WHERE id = ?
	`, messageID)

	var msg domain.Message

	err := row.Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.AuthorID,
		&msg.CreatedAt,
		&msg.ReplyTo,
		&msg.Nonce,
		&msg.Content,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "message load failed", "message_id", messageID, "error", err)
		return nil, err
	}

	msg.CreatedAt = msg.CreatedAt.UTC()

	slice := []domain.Message{msg}
	if err := d.populateReplies(slice); err != nil {
		logger.Error("database", "message replies load failed", "message_id", messageID, "error", err)
		return nil, err
	}

	return &slice[0], nil
}

func (d *Database) GetMessages(chatID, beforeID, limit int) ([]domain.Message, error) {
	var query string
	var args []any

	if beforeID > 0 {
		query = `
			SELECT
				id,
				chat_id,
				author_id,
				created_at,
				reply_to,
				nonce,
				content
			FROM messages
			WHERE chat_id = ?
			  AND id < ?
			ORDER BY id DESC
			LIMIT ?
		`
		args = []any{chatID, beforeID, limit}
	} else {
		query = `
			SELECT
				id,
				chat_id,
				author_id,
				created_at,
				reply_to,
				nonce,
				content
			FROM messages
			WHERE chat_id = ?
			ORDER BY id DESC
			LIMIT ?
		`
		args = []any{chatID, limit}
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "messages load failed", "chat_id", chatID, "before_id", beforeID, "limit", limit, "error", err)
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message

	for rows.Next() {
		var msg domain.Message

		err := rows.Scan(
			&msg.ID,
			&msg.ChatID,
			&msg.AuthorID,
			&msg.CreatedAt,
			&msg.ReplyTo,
			&msg.Nonce,
			&msg.Content,
		)
		if err != nil {
			logger.Error("database", "message scan failed", "chat_id", chatID, "error", err)
			return nil, err
		}

		msg.CreatedAt = msg.CreatedAt.UTC()

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "messages read failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	if err := d.populateReplies(messages); err != nil {
		logger.Error("database", "messages replies load failed", "chat_id", chatID, "count", len(messages), "error", err)
		return nil, err
	}

	logger.Info("database", "messages loaded", "chat_id", chatID, "count", len(messages))

	return messages, nil
}

func (d *Database) GetChatLastMessage(chatID int) (*domain.Message, error) {
	row := d.db.QueryRow(`
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		FROM messages
		WHERE chat_id = ?
		ORDER BY id DESC
		LIMIT 1
	`, chatID)

	var msg domain.Message

	err := row.Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.AuthorID,
		&msg.CreatedAt,
		&msg.ReplyTo,
		&msg.Nonce,
		&msg.Content,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "last message load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	msg.CreatedAt = msg.CreatedAt.UTC()

	slice := []domain.Message{msg}
	if err := d.populateReplies(slice); err != nil {
		logger.Error("database", "last message replies load failed", "chat_id", chatID, "message_id", msg.ID, "error", err)
		return nil, err
	}

	return &slice[0], nil
}

func (d *Database) GetLastIncomingMessageID(chatID int, userID string) (int, error) {
	var id int

	err := d.db.QueryRow(`
		SELECT id
		FROM messages
		WHERE chat_id = ?
		  AND author_id != ?
		ORDER BY id DESC
		LIMIT 1
	`, chatID, userID).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		logger.Error("database", "last incoming message load failed", "chat_id", chatID, "error", err)
		return 0, err
	}

	return id, nil
}

func (d *Database) GetChatsLastMessages(chatIDs []int) (map[int]*domain.Message, error) {
	result := make(map[int]*domain.Message)

	if len(chatIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(chatIDs))
	args := make([]any, len(chatIDs))

	for i, id := range chatIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		WITH ranked_messages AS (
			SELECT
				id,
				chat_id,
				author_id,
				created_at,
				reply_to,
				nonce,
				content,
				ROW_NUMBER() OVER (
					PARTITION BY chat_id
					ORDER BY id DESC
				) AS rn
			FROM messages
			WHERE chat_id IN (%s)
		)
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		FROM ranked_messages
		WHERE rn = 1
	`, strings.Join(placeholders, ","))

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "last messages load failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message

	for rows.Next() {
		var msg domain.Message

		err := rows.Scan(
			&msg.ID,
			&msg.ChatID,
			&msg.AuthorID,
			&msg.CreatedAt,
			&msg.ReplyTo,
			&msg.Nonce,
			&msg.Content,
		)
		if err != nil {
			logger.Error("database", "last message scan failed", "chat_count", len(chatIDs), "error", err)
			return nil, err
		}

		msg.CreatedAt = msg.CreatedAt.UTC()

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "last messages read failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}

	if err := d.populateReplies(messages); err != nil {
		logger.Error("database", "last messages replies load failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}

	for i := range messages {
		result[messages[i].ChatID] = &messages[i]
	}

	logger.Info("database", "last messages loaded", "chat_count", len(chatIDs), "count", len(result))

	return result, nil
}

func (d *Database) GetChatLastReadMessage(chatID int, userID string) (*domain.Message, error) {
	row := d.db.QueryRow(`
		SELECT
			m.id,
			m.chat_id,
			m.author_id,
			m.created_at,
			m.reply_to,
			m.nonce,
			m.content
		FROM messages m
		JOIN chats c ON c.id = m.chat_id
		WHERE m.chat_id = ?
		  AND c.last_read_message_id > 0
		  AND m.id <= c.last_read_message_id
		  AND m.author_id != ?
		ORDER BY m.id DESC
		LIMIT 1
	`, chatID, userID)

	var msg domain.Message

	err := row.Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.AuthorID,
		&msg.CreatedAt,
		&msg.ReplyTo,
		&msg.Nonce,
		&msg.Content,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "last read message load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	msg.CreatedAt = msg.CreatedAt.UTC()

	slice := []domain.Message{msg}
	if err := d.populateReplies(slice); err != nil {
		logger.Error("database", "last read message replies load failed", "chat_id", chatID, "message_id", msg.ID, "error", err)
		return nil, err
	}

	return &slice[0], nil
}

func (d *Database) GetChatsLastReadMessages(chatIDs []int, userID string) (map[int]*domain.Message, error) {
	result := make(map[int]*domain.Message)

	if len(chatIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(chatIDs))
	args := make([]any, 0, len(chatIDs)+1)

	for i, id := range chatIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}
	args = append(args, userID)

	query := fmt.Sprintf(`
		WITH ranked_messages AS (
			SELECT
				m.id,
				m.chat_id,
				m.author_id,
				m.created_at,
				m.reply_to,
				m.nonce,
				m.content,
				ROW_NUMBER() OVER (
					PARTITION BY m.chat_id
					ORDER BY m.id DESC
				) AS rn
			FROM messages m
			JOIN chats c ON c.id = m.chat_id
			WHERE m.chat_id IN (%s)
			  AND c.last_read_message_id > 0
			  AND m.id <= c.last_read_message_id
			  AND m.author_id != ?
		)
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		FROM ranked_messages
		WHERE rn = 1
	`, strings.Join(placeholders, ","))

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "last read messages load failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message

	for rows.Next() {
		var msg domain.Message

		err := rows.Scan(
			&msg.ID,
			&msg.ChatID,
			&msg.AuthorID,
			&msg.CreatedAt,
			&msg.ReplyTo,
			&msg.Nonce,
			&msg.Content,
		)
		if err != nil {
			logger.Error("database", "last read message scan failed", "chat_count", len(chatIDs), "error", err)
			return nil, err
		}

		msg.CreatedAt = msg.CreatedAt.UTC()

		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "last read messages read failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}

	if err := d.populateReplies(messages); err != nil {
		logger.Error("database", "last read messages replies load failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}

	for i := range messages {
		result[messages[i].ChatID] = &messages[i]
	}

	logger.Info("database", "last read messages loaded", "chat_count", len(chatIDs), "count", len(result))

	return result, nil
}

func (d *Database) populateReplies(messages []domain.Message) error {
	replyIDsMap := make(map[int]bool)

	for _, msg := range messages {
		if msg.ReplyTo != nil {
			replyIDsMap[*msg.ReplyTo] = true
		}
	}

	if len(replyIDsMap) == 0 {
		return nil
	}

	replyMap := make(map[int]*domain.MessageWithDecryptedData, len(replyIDsMap))
	ids := make([]any, 0, len(replyIDsMap))
	placeholders := make([]string, 0, len(replyIDsMap))

	for id := range replyIDsMap {
		ids = append(ids, id)
		placeholders = append(placeholders, "?")
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			nonce,
			content
		FROM messages
		WHERE id IN (%s)
	`, strings.Join(placeholders, ","))

	replyRows, err := d.db.Query(query, ids...)
	if err != nil {
		logger.Error("database", "replies load failed", "count", len(replyIDsMap), "error", err)
		return err
	}
	defer replyRows.Close()

	for replyRows.Next() {
		reply := new(domain.MessageWithDecryptedData)

		err := replyRows.Scan(
			&reply.ID,
			&reply.ChatID,
			&reply.AuthorID,
			&reply.CreatedAt,
			&reply.ReplyTo,
			&reply.Nonce,
			&reply.Content,
		)
		if err != nil {
			logger.Error("database", "reply scan failed", "count", len(replyIDsMap), "error", err)
			return err
		}

		reply.CreatedAt = reply.CreatedAt.UTC()

		replyMap[reply.ID] = reply
	}

	if err := replyRows.Err(); err != nil {
		logger.Error("database", "replies read failed", "count", len(replyIDsMap), "error", err)
		return err
	}

	for i := range messages {
		if messages[i].ReplyTo != nil {
			if replyMsg, exists := replyMap[*messages[i].ReplyTo]; exists {
				messages[i].ReplyToMessage = replyMsg
			}
		}
	}

	return nil
}
