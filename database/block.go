package database

import (
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SetUserBlocked(userID string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	_, err := d.db.Exec(`
		INSERT INTO blocked_users (user_id, created_at)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO NOTHING
	`, userID, time.Now().UTC())
	if err != nil {
		logger.Error("database", "blocked user save failed", "user_id", userID, "error", err)
		return err
	}
	return nil
}

func (d *Database) DeleteUserBlocked(userID string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	_, err := d.db.Exec(`DELETE FROM blocked_users WHERE user_id = ?`, userID)
	if err != nil {
		logger.Error("database", "blocked user delete failed", "user_id", userID, "error", err)
		return err
	}
	return nil
}

func (d *Database) SyncBlockedUsers(userIDs []string) error {
	if d == nil || d.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "blocked users sync transaction failed", "error", err)
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM blocked_users`); err != nil {
		logger.Error("database", "blocked users sync clear failed", "error", err)
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO blocked_users (user_id, created_at)
		VALUES (?, ?)
		ON CONFLICT(user_id) DO NOTHING
	`)
	if err != nil {
		logger.Error("database", "blocked users sync prepare failed", "error", err)
		return err
	}
	defer stmt.Close()

	now := time.Now().UTC()
	for _, userID := range userIDs {
		if userID == "" {
			continue
		}
		if _, err := stmt.Exec(userID, now); err != nil {
			logger.Error("database", "blocked users sync insert failed", "user_id", userID, "error", err)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "blocked users sync commit failed", "error", err)
		return err
	}

	logger.Info("database", "blocked users synced", "count", len(userIDs))

	return nil
}

func (d *Database) GetBlockedUsers() ([]string, error) {
	if d == nil || d.db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	rows, err := d.db.Query(`SELECT user_id FROM blocked_users ORDER BY created_at DESC`)
	if err != nil {
		logger.Error("database", "blocked users load failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			logger.Error("database", "blocked users scan failed", "error", err)
			return nil, err
		}
		userIDs = append(userIDs, userID)
	}
	return userIDs, rows.Err()
}

func (d *Database) IsUserBlocked(userID string) (bool, error) {
	if d == nil || d.db == nil {
		return false, fmt.Errorf("database is not initialized")
	}
	var exists bool
	err := d.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM blocked_users WHERE user_id = ?)`, userID).Scan(&exists)
	if err != nil {
		logger.Error("database", "blocked user lookup failed", "user_id", userID, "error", err)
		return false, err
	}
	return exists, nil
}
