package database

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	sqlite "gosqlite.org"
	"gosqlite.org/vfs/crypto"

	"github.com/ephmrl-team/bloom-root/logger"
)

type Database struct {
	db      *sqlite.DB
	closeMu sync.Mutex
}

func NewDatabase(encryptionKey []byte, storagePath string) (*Database, error) {
	logger.Info("database", "database opening")

	if len(encryptionKey) != 32 {
		logger.Error("database", "database open failed", "reason", "invalid encryption key")
		return nil, fmt.Errorf("invalid encryption key")
	}

	if storagePath == "" {
		logger.Error("database", "database open failed", "reason", "storage path is empty")
		return nil, fmt.Errorf("storage path is empty")
	}

	if err := os.MkdirAll(storagePath, 0o700); err != nil {
		logger.Error("database", "storage directory creation failed", "error", err)
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	dbPath := filepath.Join(storagePath, "bloom.db")

	db, err := crypto.Open(
		sqlite.Config{
			Path:         dbPath,
			Pragmas:      sqlite.RecommendedPragmas(),
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
		crypto.Options{
			Key: encryptionKey,
		},
	)
	if err != nil {
		logger.Error("database", "encrypted database open failed", "error", err)
		return nil, fmt.Errorf("failed to open encrypted database: %w", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS users (
	    id TEXT PRIMARY KEY,
	    username TEXT NOT NULL UNIQUE,
	    display_name TEXT,
	    description TEXT,
	    avatar TEXT,
	    avatar_thumbhash TEXT,
	    ml_kem_public_key TEXT NOT NULL,
	    ecdh_public_key TEXT NOT NULL,
	    ed_public_key TEXT NOT NULL,
	    date DATETIME NOT NULL,
	    cached_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS blocked_users (
	    user_id TEXT PRIMARY KEY,
	    created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS chats (
	    id INTEGER PRIMARY KEY,
	    members TEXT NOT NULL,
	    handshake TEXT NOT NULL,
	    chat_key TEXT NOT NULL,
	    sync_key TEXT NOT NULL,
	    last_read_message_id INTEGER NOT NULL DEFAULT 0,
	    last_read_at DATETIME,
	    unread_count INTEGER NOT NULL DEFAULT 0,
	    is_muted INTEGER NOT NULL DEFAULT 0,
	    is_pinned INTEGER NOT NULL DEFAULT 0,
	    pinned_at DATETIME,
	    peer_last_read_message_id INTEGER NOT NULL DEFAULT 0,
	    peer_last_read_at DATETIME,
	    shared_wallpaper TEXT NOT NULL DEFAULT '',
	    local_wallpaper TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS messages (
	    id INTEGER PRIMARY KEY,
	    chat_id INTEGER NOT NULL,
	    author_id TEXT NOT NULL,
	    reply_to INTEGER,
	    thread_root_id INTEGER,
	    nonce TEXT NOT NULL,
	    content TEXT NOT NULL,
		created_at DATETIME NOT NULL,

	    FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE,
	    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE,
	    FOREIGN KEY (reply_to) REFERENCES messages(id) ON DELETE SET NULL
	);

	CREATE TABLE IF NOT EXISTS chat_sync_states (
	    chat_id INTEGER PRIMARY KEY,
	    oldest_contiguous_id INTEGER NOT NULL DEFAULT 0,
	    newest_contiguous_id INTEGER NOT NULL DEFAULT 0,
	    last_deletion_id INTEGER NOT NULL DEFAULT 0,

	    FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS chat_deletions (
	    chat_id INTEGER PRIMARY KEY,
	    last_message_id INTEGER NOT NULL DEFAULT 0,
	    deleted_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS drafts (
	    chat_id INTEGER PRIMARY KEY,
	    content TEXT NOT NULL,
	    updated_at DATETIME NOT NULL,

	    FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS unsent_messages (
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
	    chat_id INTEGER NOT NULL,
	    reply_to INTEGER,
	    content TEXT NOT NULL,
	    client_message_id TEXT NOT NULL UNIQUE,
	    created_at DATETIME NOT NULL,

	    FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_unsent_messages_chat_id
	    ON unsent_messages(chat_id, id);

	CREATE TABLE IF NOT EXISTS pending_sends (
	    chat_id INTEGER NOT NULL,
	    reply_to INTEGER NOT NULL,
	    content_hash TEXT NOT NULL,
	    client_message_id TEXT NOT NULL,
	    created_at DATETIME NOT NULL,

	    UNIQUE (chat_id, reply_to, content_hash),

	    FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_pending_sends_created_at
	    ON pending_sends(created_at);

	CREATE TABLE IF NOT EXISTS media_keys (
	    file_id TEXT PRIMARY KEY,
	    file_key TEXT NOT NULL,
	    created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS favorite_messages (
	    id TEXT PRIMARY KEY,
	    source_message_id INTEGER NOT NULL UNIQUE,
	    source_chat_id INTEGER NOT NULL,
	    version TEXT NOT NULL,
	    message_ciphertext TEXT NOT NULL,
	    message_nonce TEXT NOT NULL,
	    message_salt TEXT NOT NULL,
	    message_key_ciphertext TEXT NOT NULL,
	    message_key_nonce TEXT NOT NULL,
	    created_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_favorite_messages_created_at
	    ON favorite_messages(created_at DESC, id DESC);

	CREATE TABLE IF NOT EXISTS user_settings (
	    key TEXT PRIMARY KEY,
	    value TEXT NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_messages_chat_id_id
	    ON messages(chat_id, id);

	CREATE INDEX IF NOT EXISTS idx_messages_author_id
	    ON messages(author_id);

	CREATE INDEX IF NOT EXISTS idx_messages_reply_to
	    ON messages(reply_to);

	CREATE INDEX IF NOT EXISTS idx_messages_created_at
    	ON messages(created_at);
	`

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		logger.Error("database", "database schema creation failed", "error", err)
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	rows, err := db.Query(`
		SELECT 1
		FROM pragma_table_info('chat_sync_states')
		WHERE name = 'newest_contiguous_id'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chat_sync_states schema: %w", err)
	}
	hasNewestContiguousID := rows.Next()
	rows.Close()

	if !hasNewestContiguousID {
		if _, err := db.Exec(`
			ALTER TABLE chat_sync_states
			ADD COLUMN newest_contiguous_id INTEGER NOT NULL DEFAULT 0
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add newest_contiguous_id: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chat_sync_states')
		WHERE name = 'last_deletion_id'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chat_sync_states schema: %w", err)
	}
	hasLastDeletionID := rows.Next()
	rows.Close()

	if !hasLastDeletionID {
		if _, err := db.Exec(`
			ALTER TABLE chat_sync_states
			ADD COLUMN last_deletion_id INTEGER NOT NULL DEFAULT 0
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add last_deletion_id: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('messages')
		WHERE name = 'thread_root_id'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect messages schema: %w", err)
	}
	hasThreadRootID := rows.Next()
	rows.Close()

	if !hasThreadRootID {
		if _, err := db.Exec(`
			ALTER TABLE messages
			ADD COLUMN thread_root_id INTEGER
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add thread_root_id: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	if _, err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_messages_thread_root_id
		    ON messages(thread_root_id)
	`); err != nil {
		db.Close()
		logger.Error("database", "database schema migration failed", "error", err)
		return nil, fmt.Errorf("failed to create thread_root_id index: %w", err)
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('users')
		WHERE name = 'cached_at'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect users schema: %w", err)
	}
	hasCachedAt := rows.Next()
	rows.Close()

	if !hasCachedAt {
		if _, err := db.Exec(`
			ALTER TABLE users
			ADD COLUMN cached_at DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00'
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add cached_at: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('users')
		WHERE name = 'avatar'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect users schema: %w", err)
	}
	hasAvatar := rows.Next()
	rows.Close()

	if !hasAvatar {
		if _, err := db.Exec(`
			ALTER TABLE users
			ADD COLUMN avatar TEXT
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add avatar: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('users')
		WHERE name = 'avatar_thumbhash'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect users schema: %w", err)
	}
	hasAvatarThumbhash := rows.Next()
	rows.Close()

	if !hasAvatarThumbhash {
		if _, err := db.Exec(`
			ALTER TABLE users
			ADD COLUMN avatar_thumbhash TEXT
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add avatar_thumbhash: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chats')
		WHERE name = 'is_muted'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
	}
	hasIsMuted := rows.Next()
	rows.Close()

	if !hasIsMuted {
		if _, err := db.Exec(`
			ALTER TABLE chats
			ADD COLUMN is_muted INTEGER NOT NULL DEFAULT 0
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add is_muted: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chats')
		WHERE name = 'is_pinned'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
	}
	hasIsPinned := rows.Next()
	rows.Close()

	if !hasIsPinned {
		if _, err := db.Exec(`
			ALTER TABLE chats
			ADD COLUMN is_pinned INTEGER NOT NULL DEFAULT 0
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add is_pinned: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chats')
		WHERE name = 'pinned_at'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
	}
	hasPinnedAt := rows.Next()
	rows.Close()

	if !hasPinnedAt {
		if _, err := db.Exec(`
			ALTER TABLE chats
			ADD COLUMN pinned_at DATETIME
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add pinned_at: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chats')
		WHERE name = 'peer_last_read_message_id'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
	}
	hasPeerLastReadMessageID := rows.Next()
	rows.Close()

	if !hasPeerLastReadMessageID {
		if _, err := db.Exec(`
			ALTER TABLE chats
			ADD COLUMN peer_last_read_message_id INTEGER NOT NULL DEFAULT 0
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add peer_last_read_message_id: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	rows, err = db.Query(`
		SELECT 1
		FROM pragma_table_info('chats')
		WHERE name = 'peer_last_read_at'
	`)
	if err != nil {
		db.Close()
		logger.Error("database", "database schema inspection failed", "error", err)
		return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
	}
	hasPeerLastReadAt := rows.Next()
	rows.Close()

	if !hasPeerLastReadAt {
		if _, err := db.Exec(`
			ALTER TABLE chats
			ADD COLUMN peer_last_read_at DATETIME
		`); err != nil {
			db.Close()
			logger.Error("database", "database schema migration failed", "error", err)
			return nil, fmt.Errorf("failed to add peer_last_read_at: %w", err)
		}

		logger.Info("database", "database schema migrated")
	}

	for _, column := range []string{"shared_wallpaper", "local_wallpaper"} {
		rows, err = db.Query(`
			SELECT 1
			FROM pragma_table_info('chats')
			WHERE name = ?
		`, column)
		if err != nil {
			db.Close()
			logger.Error("database", "database schema inspection failed", "error", err)
			return nil, fmt.Errorf("failed to inspect chats schema: %w", err)
		}
		hasColumn := rows.Next()
		rows.Close()

		if !hasColumn {
			if _, err := db.Exec(`
				ALTER TABLE chats
				ADD COLUMN ` + column + ` TEXT NOT NULL DEFAULT ''
			`); err != nil {
				db.Close()
				logger.Error("database", "database schema migration failed", "error", err)
				return nil, fmt.Errorf("failed to add %s: %w", column, err)
			}

			logger.Info("database", "database schema migrated")
		}
	}

	logger.Success("database", "database opened")

	return &Database{db: db}, nil
}

func (d *Database) ClearAll() error {
	logger.Info("database", "database clear started")

	if d == nil || d.db == nil {
		logger.Warn("database", "database clear skipped", "reason", "database is not initialized")
		return fmt.Errorf("database is not initialized")
	}

	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "database clear failed", "reason", "begin transaction", "error", err)
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, table := range []string{
		"drafts",
		"unsent_messages",
		"pending_sends",
		"favorite_messages",
		"media_keys",
		"messages",
		"chat_sync_states",
		"chat_deletions",
		"chats",
		"blocked_users",
		"user_settings",
		"users",
	} {
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			logger.Error("database", "database table clear failed", "table", table, "error", err)
			return fmt.Errorf("failed to clear %s: %w", table, err)
		}
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "database clear commit failed", "error", err)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	if _, err := d.db.Exec("VACUUM"); err != nil {
		logger.Error("database", "database vacuum failed", "error", err)
		return fmt.Errorf("failed to vacuum database: %w", err)
	}

	logger.Success("database", "database cleared")

	return nil
}

func (d *Database) Close() error {
	if d == nil {
		return nil
	}

	logger.Info("database", "database closing")

	d.closeMu.Lock()
	defer d.closeMu.Unlock()

	if d.db == nil {
		logger.Info("database", "database already closed")
		return nil
	}

	db := d.db
	d.db = nil

	_, checkpointErr := db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	closeErr := db.Close()
	err := errors.Join(checkpointErr, closeErr)
	if err != nil {
		logger.Error("database", "database close failed", "error", err)
		return err
	}

	logger.Success("database", "database closed")

	return nil
}
