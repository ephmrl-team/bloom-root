package database

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SaveChat(chat domain.Chat, chatKey, syncKey []byte) error {
	membersJSON, err := json.Marshal(stripUserBlockState(chat.Members))
	if err != nil {
		logger.Error("database", "chat members marshal failed", "chat_id", chat.ID, "error", err)
		return err
	}

	handshakeJSON, err := json.Marshal(chat.Handshake)
	if err != nil {
		logger.Error("database", "chat handshake marshal failed", "chat_id", chat.ID, "error", err)
		return err
	}

	encodedChatKey := base64.StdEncoding.EncodeToString(chatKey)
	encodedSyncKey := base64.StdEncoding.EncodeToString(syncKey)

	isMuted := 0
	if chat.IsMuted {
		isMuted = 1
	}

	isPinned := 0
	var pinnedAt any
	if chat.IsPinned {
		isPinned = 1
		if chat.PinnedAt != nil {
			pinnedAt = chat.PinnedAt.UTC()
		} else {
			pinnedAt = time.Now().UTC()
		}
	}

	sharedWallpaper := wallpaperPayload(chat.SharedWallpaper)
	localWallpaper := wallpaperPayload(chat.LocalWallpaper)

	_, err = d.db.Exec(`
		INSERT INTO chats (id, members, handshake, chat_key, sync_key, is_muted, is_pinned, pinned_at, shared_wallpaper, local_wallpaper, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			members = excluded.members,
			handshake = excluded.handshake,
			chat_key = excluded.chat_key,
			sync_key = excluded.sync_key,
			is_muted = excluded.is_muted,
			is_pinned = excluded.is_pinned,
			pinned_at = CASE
				WHEN excluded.is_pinned = 1 THEN COALESCE(chats.pinned_at, excluded.pinned_at)
				ELSE NULL
			END,
			shared_wallpaper = excluded.shared_wallpaper,
			local_wallpaper = excluded.local_wallpaper;
	`, chat.ID, string(membersJSON), string(handshakeJSON), encodedChatKey, encodedSyncKey, isMuted, isPinned, pinnedAt, sharedWallpaper, localWallpaper, chat.CreatedAt)
	if err != nil {
		logger.Error("database", "chat save failed", "chat_id", chat.ID, "error", err)
		return err
	}

	logger.Info("database", "chat saved", "chat_id", chat.ID)

	return nil
}

func (d *Database) SaveChats(chats []domain.ChatWithKeys) error {
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "chats transaction failed", "count", len(chats), "error", err)
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO chats (
			id,
			members,
			handshake,
			chat_key,
			sync_key,
			is_muted,
			is_pinned,
			pinned_at,
			shared_wallpaper,
			local_wallpaper,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			members = excluded.members,
			handshake = excluded.handshake,
			chat_key = excluded.chat_key,
			sync_key = excluded.sync_key,
			is_muted = excluded.is_muted,
			is_pinned = excluded.is_pinned,
			pinned_at = CASE
				WHEN excluded.is_pinned = 1 THEN COALESCE(chats.pinned_at, excluded.pinned_at)
				ELSE NULL
			END,
			shared_wallpaper = excluded.shared_wallpaper,
			local_wallpaper = excluded.local_wallpaper;
	`)
	if err != nil {
		logger.Error("database", "chats prepare failed", "count", len(chats), "error", err)
		return err
	}
	defer stmt.Close()

	for _, chat := range chats {
		membersJSON, err := json.Marshal(stripUserBlockState(chat.Members))
		if err != nil {
			logger.Error("database", "chat members marshal failed", "chat_id", chat.ID, "error", err)
			return err
		}

		handshakeJSON, err := json.Marshal(chat.Handshake)
		if err != nil {
			logger.Error("database", "chat handshake marshal failed", "chat_id", chat.ID, "error", err)
			return err
		}

		encodedChatKey := base64.StdEncoding.EncodeToString(chat.ChatKey)
		encodedSyncKey := base64.StdEncoding.EncodeToString(chat.SyncKey)

		isMuted := 0
		if chat.IsMuted {
			isMuted = 1
		}

		isPinned := 0
		var pinnedAt any
		if chat.IsPinned {
			isPinned = 1
			if chat.PinnedAt != nil {
				pinnedAt = chat.PinnedAt.UTC()
			} else {
				pinnedAt = time.Now().UTC()
			}
		}

		sharedWallpaper := wallpaperPayload(chat.SharedWallpaper)
		localWallpaper := wallpaperPayload(chat.LocalWallpaper)

		_, err = stmt.Exec(
			chat.ID,
			string(membersJSON),
			string(handshakeJSON),
			encodedChatKey,
			encodedSyncKey,
			isMuted,
			isPinned,
			pinnedAt,
			sharedWallpaper,
			localWallpaper,
			chat.CreatedAt,
		)
		if err != nil {
			logger.Error("database", "chat save failed", "chat_id", chat.ID, "error", err)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "chats commit failed", "count", len(chats), "error", err)
		return err
	}

	logger.Info("database", "chats saved", "count", len(chats))

	return nil
}

func (d *Database) GetChat(chatID int, userID string) (*domain.ChatWithKeys, error) {
	row := d.db.QueryRow(`
		SELECT id, members, handshake, chat_key, sync_key, last_read_message_id, last_read_at,
		       peer_last_read_message_id, peer_last_read_at, unread_count, is_muted, is_pinned, pinned_at,
		       shared_wallpaper, local_wallpaper, created_at
		FROM chats
		WHERE id = ?
	`, chatID)

	var (
		chat           domain.RawChat
		membersJSON    string
		handshakeJSON  string
		encodedChatKey string
		encodedSyncKey string
		lastReadAt     sql.NullTime
		peerLastReadAt sql.NullTime
		pinnedAt       sql.NullTime
	)
	var sharedWallpaper, localWallpaper string

	chatWithKeys := &domain.ChatWithKeys{}

	err := row.Scan(
		&chat.ID,
		&membersJSON,
		&handshakeJSON,
		&encodedChatKey,
		&encodedSyncKey,
		&chatWithKeys.LastReadMessageID,
		&lastReadAt,
		&chatWithKeys.PeerLastReadMessageID,
		&peerLastReadAt,
		&chatWithKeys.UnreadCount,
		&chat.IsMuted,
		&chat.IsPinned,
		&pinnedAt,
		&sharedWallpaper,
		&localWallpaper,
		&chat.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "chat load failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if lastReadAt.Valid {
		at := lastReadAt.Time.UTC()
		chatWithKeys.LastReadAt = &at
	}

	if peerLastReadAt.Valid {
		at := peerLastReadAt.Time.UTC()
		chatWithKeys.PeerLastReadAt = &at
	}

	if pinnedAt.Valid {
		at := pinnedAt.Time.UTC()
		chat.PinnedAt = &at
	}
	chat.SharedWallpaper = wallpaperFromPayload(sharedWallpaper)
	chat.LocalWallpaper = wallpaperFromPayload(localWallpaper)

	if err := json.Unmarshal([]byte(membersJSON), &chat.Members); err != nil {
		logger.Error("database", "chat members unmarshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(handshakeJSON), &chat.Handshake); err != nil {
		logger.Error("database", "chat handshake unmarshal failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chatKeyBytes, err := base64.StdEncoding.DecodeString(encodedChatKey)
	if err != nil {
		logger.Error("database", "chat key decode failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	syncKeyBytes, err := base64.StdEncoding.DecodeString(encodedSyncKey)
	if err != nil {
		logger.Error("database", "chat sync key decode failed", "chat_id", chatID, "error", err)
		return nil, err
	}

	chatWithKeys.RawChat = chat
	chatWithKeys.ChatKey = chatKeyBytes
	chatWithKeys.SyncKey = syncKeyBytes

	lastMsg, err := d.GetChatLastMessage(chatID)
	if err != nil {
		return nil, err
	}
	chatWithKeys.LastMessage = lastMsg

	lastReadMsg, err := d.GetChatLastReadMessage(chatID, userID)
	if err != nil {
		return nil, err
	}
	chatWithKeys.LastReadMessage = lastReadMsg

	logger.Info("database", "chat loaded", "chat_id", chatID)

	return chatWithKeys, nil
}

func (d *Database) GetChats(userID string) ([]domain.ChatWithKeys, error) {
	rows, err := d.db.Query(`
		SELECT id, members, handshake, chat_key, sync_key, last_read_message_id, last_read_at,
		       peer_last_read_message_id, peer_last_read_at, unread_count, is_muted, is_pinned, pinned_at,
		       shared_wallpaper, local_wallpaper, created_at
		FROM chats
		WHERE NOT EXISTS (
			SELECT 1
			FROM chat_deletions d
			WHERE d.chat_id = chats.id
			  AND NOT EXISTS (
				SELECT 1
				FROM messages m
				WHERE m.chat_id = chats.id
				  AND m.id > d.last_message_id
			  )
		)
	`)
	if err != nil {
		logger.Error("database", "chats load failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	var chats []domain.ChatWithKeys
	var chatIDs []int

	for rows.Next() {
		var (
			chat           domain.RawChat
			membersJSON    string
			handshakeJSON  string
			encodedChatKey string
			encodedSyncKey string
			lastReadAt     sql.NullTime
			peerLastReadAt sql.NullTime
			pinnedAt       sql.NullTime
			lastReadID     int
			peerLastReadID int
			unreadCount    int
		)
		var sharedWallpaper, localWallpaper string

		if err := rows.Scan(
			&chat.ID,
			&membersJSON,
			&handshakeJSON,
			&encodedChatKey,
			&encodedSyncKey,
			&lastReadID,
			&lastReadAt,
			&peerLastReadID,
			&peerLastReadAt,
			&unreadCount,
			&chat.IsMuted,
			&chat.IsPinned,
			&pinnedAt,
			&sharedWallpaper,
			&localWallpaper,
			&chat.CreatedAt,
		); err != nil {
			logger.Error("database", "chat scan failed", "error", err)
			return nil, err
		}

		if err := json.Unmarshal([]byte(membersJSON), &chat.Members); err != nil {
			logger.Error("database", "chat members unmarshal failed", "chat_id", chat.ID, "error", err)
			return nil, err
		}

		if err := json.Unmarshal([]byte(handshakeJSON), &chat.Handshake); err != nil {
			logger.Error("database", "chat handshake unmarshal failed", "chat_id", chat.ID, "error", err)
			return nil, err
		}

		chatKeyBytes, err := base64.StdEncoding.DecodeString(encodedChatKey)
		if err != nil {
			logger.Error("database", "chat key decode failed", "chat_id", chat.ID, "error", err)
			return nil, err
		}

		syncKeyBytes, err := base64.StdEncoding.DecodeString(encodedSyncKey)
		if err != nil {
			logger.Error("database", "chat sync key decode failed", "chat_id", chat.ID, "error", err)
			return nil, err
		}

		if pinnedAt.Valid {
			at := pinnedAt.Time.UTC()
			chat.PinnedAt = &at
		}
		chat.SharedWallpaper = wallpaperFromPayload(sharedWallpaper)
		chat.LocalWallpaper = wallpaperFromPayload(localWallpaper)

		chatWithKeys := domain.ChatWithKeys{
			RawChat:               chat,
			ChatKey:               chatKeyBytes,
			SyncKey:               syncKeyBytes,
			LastReadMessageID:     lastReadID,
			PeerLastReadMessageID: peerLastReadID,
			UnreadCount:           unreadCount,
		}

		if lastReadAt.Valid {
			at := lastReadAt.Time.UTC()
			chatWithKeys.LastReadAt = &at
		}

		if peerLastReadAt.Valid {
			at := peerLastReadAt.Time.UTC()
			chatWithKeys.PeerLastReadAt = &at
		}

		chats = append(chats, chatWithKeys)

		chatIDs = append(chatIDs, chat.ID)
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "chats read failed", "error", err)
		return nil, err
	}

	if len(chatIDs) > 0 {
		lastMessagesMap, err := d.GetChatsLastMessages(chatIDs)
		if err != nil {
			return nil, err
		}

		lastReadMessagesMap, err := d.GetChatsLastReadMessages(chatIDs, userID)
		if err != nil {
			return nil, err
		}

		for i := range chats {
			chats[i].LastMessage = lastMessagesMap[chats[i].ID]
			chats[i].LastReadMessage = lastReadMessagesMap[chats[i].ID]
		}
	}

	logger.Info("database", "chats loaded", "count", len(chats))

	return chats, nil
}

func (d *Database) EditChatMembers(chatID int, newMembers []domain.User) error {
	membersJSON, err := json.Marshal(stripUserBlockState(&newMembers))
	if err != nil {
		logger.Error("database", "chat members marshal failed", "chat_id", chatID, "error", err)
		return err
	}

	query := `UPDATE chats SET members = ? WHERE id = ?;`
	result, err := d.db.Exec(query, string(membersJSON), chatID)
	if err != nil {
		logger.Error("database", "chat members update failed", "chat_id", chatID, "error", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.Error("database", "chat members affected rows failed", "chat_id", chatID, "error", err)
		return err
	}
	if rowsAffected == 0 {
		logger.Warn("database", "chat not found", "chat_id", chatID)
		return fmt.Errorf("chat with ID %d not found", chatID)
	}

	logger.Info("database", "chat members updated", "chat_id", chatID, "count", len(newMembers))

	return nil
}

func (d *Database) GetMissingChatIDs(chatIDs []int) ([]int, error) {
	if len(chatIDs) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(chatIDs))
	args := make([]any, len(chatIDs))

	for i, id := range chatIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT id
		FROM chats
		WHERE id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := d.db.Query(query, args...)
	if err != nil {
		logger.Error("database", "missing chats lookup failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}
	defer rows.Close()

	existing := make(map[int]struct{})

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			logger.Error("database", "missing chats scan failed", "chat_count", len(chatIDs), "error", err)
			return nil, err
		}
		existing[id] = struct{}{}
	}

	if err := rows.Err(); err != nil {
		logger.Error("database", "missing chats read failed", "chat_count", len(chatIDs), "error", err)
		return nil, err
	}

	var missing []int
	for _, id := range chatIDs {
		if _, ok := existing[id]; !ok {
			missing = append(missing, id)
		}
	}

	logger.Info("database", "missing chats checked", "chat_count", len(chatIDs), "missing_count", len(missing))

	return missing, nil
}

func (d *Database) SaveChatReadState(chatID, lastReadMessageID int, lastReadAt *time.Time, unreadCount int) error {
	if unreadCount < 0 {
		unreadCount = 0
	}

	var readAt any
	if lastReadAt != nil {
		readAt = lastReadAt.UTC()
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET last_read_message_id = ?,
		    last_read_at = ?,
		    unread_count = ?
		WHERE id = ?
	`, lastReadMessageID, readAt, unreadCount, chatID)
	if err != nil {
		logger.Error("database", "chat read state save failed", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "unread_count", unreadCount, "error", err)
		return err
	}

	logger.Info("database", "chat read state saved", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "unread_count", unreadCount)

	return nil
}

func (d *Database) AdvanceChatReadState(chatID, lastReadMessageID int, lastReadAt time.Time, unreadCount int) error {
	if unreadCount < 0 {
		unreadCount = 0
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET last_read_message_id = CASE
		        WHEN ? > last_read_message_id THEN ?
		        ELSE last_read_message_id
		    END,
		    last_read_at = CASE
		        WHEN ? > last_read_message_id THEN ?
		        ELSE last_read_at
		    END,
		    unread_count = ?
		WHERE id = ?
	`, lastReadMessageID, lastReadMessageID, lastReadMessageID, lastReadAt.UTC(), unreadCount, chatID)
	if err != nil {
		logger.Error("database", "chat read state advance failed", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "unread_count", unreadCount, "error", err)
		return err
	}

	logger.Info("database", "chat read state advanced", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "unread_count", unreadCount)

	return nil
}

func (d *Database) AdvanceChatPeerReadState(chatID, lastReadMessageID int, lastReadAt time.Time) error {
	if lastReadMessageID <= 0 {
		return nil
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET peer_last_read_message_id = CASE
		        WHEN ? > peer_last_read_message_id THEN ?
		        ELSE peer_last_read_message_id
		    END,
		    peer_last_read_at = CASE
		        WHEN ? > peer_last_read_message_id THEN ?
		        ELSE peer_last_read_at
		    END
		WHERE id = ?
	`, lastReadMessageID, lastReadMessageID, lastReadMessageID, lastReadAt.UTC(), chatID)
	if err != nil {
		logger.Error("database", "chat peer read state advance failed", "chat_id", chatID, "last_read_message_id", lastReadMessageID, "error", err)
		return err
	}

	logger.Info("database", "chat peer read state advanced", "chat_id", chatID, "last_read_message_id", lastReadMessageID)

	return nil
}

func (d *Database) SetChatUnreadCount(chatID, unreadCount int) error {
	if unreadCount < 0 {
		unreadCount = 0
	}

	_, err := d.db.Exec(`
		UPDATE chats
		SET unread_count = ?
		WHERE id = ?
	`, unreadCount, chatID)
	if err != nil {
		logger.Error("database", "chat unread save failed", "chat_id", chatID, "unread_count", unreadCount, "error", err)
		return err
	}

	logger.Info("database", "chat unread saved", "chat_id", chatID, "unread_count", unreadCount)

	return nil
}

func (d *Database) DeleteChat(chatID int) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	if _, err := d.db.Exec(`DELETE FROM drafts WHERE chat_id = ?`, chatID); err != nil {
		logger.Error("database", "chat draft delete failed", "chat_id", chatID, "error", err)
		return err
	}
	if _, err := d.db.Exec(`DELETE FROM unsent_messages WHERE chat_id = ?`, chatID); err != nil {
		logger.Error("database", "chat unsent messages delete failed", "chat_id", chatID, "error", err)
		return err
	}
	_, err := d.db.Exec(`DELETE FROM chats WHERE id = ?`, chatID)
	if err != nil {
		logger.Error("database", "chat delete failed", "chat_id", chatID, "error", err)
		return err
	}
	return nil
}

func stripUserBlockState(users *[]domain.User) *[]domain.User {
	if users == nil {
		return nil
	}

	stripped := make([]domain.User, len(*users))
	for i, user := range *users {
		user.IsBlocked = false
		stripped[i] = user
	}

	return &stripped
}

func (d *Database) HasPendingSends(chatID int) (bool, error) {
	if d == nil || d.db == nil {
		return false, fmt.Errorf("database is not initialized")
	}
	var exists bool
	err := d.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pending_sends WHERE chat_id = ?)`, chatID).Scan(&exists)
	if err != nil {
		logger.Error("database", "pending sends lookup failed", "chat_id", chatID, "error", err)
		return false, err
	}
	return exists, nil
}
