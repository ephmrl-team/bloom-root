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

func rawMessageThreadRootID(message *domain.RawMessageWithReply) *int {
	if message == nil {
		return nil
	}
	if message.ThreadRootID != nil {
		return message.ThreadRootID
	}
	if message.Thread != nil {
		rootID := message.Thread.RootID
		return &rootID
	}
	return nil
}

func messageThreadRootID(message *domain.Message) *int {
	if message == nil {
		return nil
	}
	return rawMessageThreadRootID(&message.RawMessageWithReply)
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

		replyThreadRootID := rawMessageThreadRootID(&message.ReplyToMessage.RawMessageWithReply)

		_, err := tx.Exec(`
			INSERT INTO messages (
				id,
				chat_id,
				author_id,
				created_at,
				reply_to,
				thread_root_id,
				nonce,
				content
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				chat_id = excluded.chat_id,
				author_id = excluded.author_id,
				reply_to = excluded.reply_to,
				thread_root_id = COALESCE(excluded.thread_root_id, messages.thread_root_id),
				nonce = excluded.nonce,
				content = excluded.content;
		`,
			message.ReplyToMessage.ID,
			message.ReplyToMessage.ChatID,
			message.ReplyToMessage.AuthorID,
			replyCreatedAt,
			message.ReplyToMessage.ReplyTo,
			replyThreadRootID,
			message.ReplyToMessage.Nonce,
			message.ReplyToMessage.Content,
		)
		if err != nil {
			return err
		}

		saveMediaKeysTx(tx, message.ReplyToMessage.Content)
	}

	if message.ReplyTo != nil && message.ReplyToMessage == nil {
		var exists int
		err := tx.QueryRow(`SELECT 1 FROM messages WHERE id = ?`, *message.ReplyTo).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			logger.Warn(
				"database",
				"message reply target missing, dropping reply",
				"message_id", message.ID,
				"reply_to", *message.ReplyTo,
			)
			message.ReplyTo = nil
		} else if err != nil {
			return err
		}
	}

	createdAt := messageCreatedAt(message)
	threadRootID := messageThreadRootID(message)

	_, err := tx.Exec(`
		INSERT INTO messages (
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			thread_root_id,
			nonce,
			content
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			chat_id = excluded.chat_id,
			author_id = excluded.author_id,
			reply_to = excluded.reply_to,
			thread_root_id = COALESCE(excluded.thread_root_id, messages.thread_root_id),
			nonce = excluded.nonce,
			content = excluded.content;
	`,
		message.ID,
		message.ChatID,
		message.AuthorID,
		createdAt,
		message.ReplyTo,
		threadRootID,
		message.Nonce,
		message.Content,
	)
	if err != nil {
		return err
	}

	saveMediaKeysTx(tx, message.Content)

	return nil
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
			thread_root_id,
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
		&msg.ThreadRootID,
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
				thread_root_id,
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
				thread_root_id,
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
			&msg.ThreadRootID,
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

func (d *Database) GetMessageThreadRootID(messageID int) (int, error) {
	var rootID *int

	err := d.db.QueryRow(`
		SELECT thread_root_id
		FROM messages
		WHERE id = ?
	`, messageID).Scan(&rootID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		logger.Error("database", "message thread root load failed", "message_id", messageID, "error", err)
		return 0, err
	}

	if rootID == nil {
		return 0, nil
	}

	return *rootID, nil
}

func (d *Database) GetThreadMessages(rootID, beforeID, afterID, limit int) ([]domain.Message, error) {
	where := "id = ? OR thread_root_id = ?"
	order := "id DESC"
	args := []any{rootID, rootID}

	if beforeID > 0 {
		where = "thread_root_id = ? AND id > ? AND id < ?"
		args = []any{rootID, rootID, beforeID}
	} else if afterID > 0 {
		where = "thread_root_id = ? AND id > ?"
		order = "id ASC"
		args = []any{rootID, afterID}
	}

	args = append(args, limit)

	query := fmt.Sprintf(`
		SELECT
			id,
			chat_id,
			author_id,
			created_at,
			reply_to,
			thread_root_id,
			nonce,
			content
		FROM messages
		WHERE %s
		ORDER BY %s
		LIMIT ?
	`, where, order)

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "thread messages load failed", "root_id", rootID, "before_id", beforeID, "after_id", afterID, "error", err)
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
			&msg.ThreadRootID,
			&msg.Nonce,
			&msg.Content,
		)
		if err != nil {
			logger.Error("database", "thread message scan failed", "root_id", rootID, "error", err)
			return nil, err
		}

		msg.CreatedAt = msg.CreatedAt.UTC()
		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "thread messages read failed", "root_id", rootID, "error", err)
		return nil, err
	}

	if err := d.populateReplies(messages); err != nil {
		logger.Error("database", "thread message replies load failed", "root_id", rootID, "error", err)
		return nil, err
	}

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
			thread_root_id,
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
		&msg.ThreadRootID,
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
				thread_root_id,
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
			thread_root_id,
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
			&msg.ThreadRootID,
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
			m.thread_root_id,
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
		&msg.ThreadRootID,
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
				m.thread_root_id,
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
			thread_root_id,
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
			&msg.ThreadRootID,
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
			thread_root_id,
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
			&reply.ThreadRootID,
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

func (d *Database) DeleteMessage(chatID, messageID int, userID string) (bool, error) {
	if d == nil || d.db == nil {
		return false, fmt.Errorf("database is not initialized")
	}

	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "message delete transaction failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}
	defer tx.Rollback()

	var authorID string
	err = tx.QueryRow(`
		SELECT author_id
		FROM messages
		WHERE id = ?
		  AND chat_id = ?
	`, messageID, chatID).Scan(&authorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logger.Error("database", "message delete lookup failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}

	var lastReadMessageID, unreadCount int
	err = tx.QueryRow(`
		SELECT last_read_message_id, unread_count
		FROM chats
		WHERE id = ?
	`, chatID).Scan(&lastReadMessageID, &unreadCount)
	if err != nil {
		logger.Error("database", "message delete chat state load failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}

	wasUnread := messageID > lastReadMessageID && authorID != userID

	if _, err := tx.Exec(`
		DELETE FROM messages
		WHERE id = ?
		  AND chat_id = ?
	`, messageID, chatID); err != nil {
		logger.Error("database", "message delete failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}

	if lastReadMessageID == messageID {
		var previousMessageID int
		if err := tx.QueryRow(`
			SELECT COALESCE(MAX(id), 0)
			FROM messages
			WHERE chat_id = ?
			  AND id < ?
		`, chatID, messageID).Scan(&previousMessageID); err != nil {
			logger.Error("database", "message delete previous read lookup failed", "chat_id", chatID, "message_id", messageID, "error", err)
			return false, err
		}
		lastReadMessageID = previousMessageID
	}

	if wasUnread && unreadCount > 0 {
		unreadCount--
	}

	if _, err := tx.Exec(`
		UPDATE chats
		SET last_read_message_id = ?,
		    unread_count = ?
		WHERE id = ?
	`, lastReadMessageID, unreadCount, chatID); err != nil {
		logger.Error("database", "message delete chat state save failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "message delete commit failed", "chat_id", chatID, "message_id", messageID, "error", err)
		return false, err
	}

	logger.Info("database", "message deleted", "chat_id", chatID, "message_id", messageID, "unread_count", unreadCount)

	return true, nil
}
