package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
)

func (d *Database) SaveUser(user *domain.User) error {
	_, err := d.db.Exec(`
		INSERT INTO users (id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, cached_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
		    username = excluded.username,
		    display_name = excluded.display_name,
		    description = excluded.description,
		    avatar = excluded.avatar,
		    avatar_thumbhash = excluded.avatar_thumbhash,
		    ml_kem_public_key = excluded.ml_kem_public_key,
		    ecdh_public_key = excluded.ecdh_public_key,
		    ed_public_key = excluded.ed_public_key,
		    date = excluded.date,
		    cached_at = excluded.cached_at;
	`, user.ID, user.Username, user.DisplayName, user.Description, user.Avatar, user.AvatarThumbhash, user.MlKemPublicKey, user.EcdhPublicKey, user.EdPublicKey, user.Date, time.Now().UTC())
	if err != nil {
		logger.Error("database", "user save failed", "user_id", user.ID, "error", err)
		return err
	}

	logger.Info("database", "user saved", "user_id", user.ID)

	return nil
}

func (d *Database) SaveUsers(users []domain.User) error {
	tx, err := d.db.Begin()
	if err != nil {
		logger.Error("database", "users transaction failed", "count", len(users), "error", err)
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO users (id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, cached_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			username = excluded.username,
			display_name = excluded.display_name,
			description = excluded.description,
			avatar = excluded.avatar,
			avatar_thumbhash = excluded.avatar_thumbhash,
			ml_kem_public_key = excluded.ml_kem_public_key,
			ecdh_public_key = excluded.ecdh_public_key,
			ed_public_key = excluded.ed_public_key,
			date = excluded.date,
			cached_at = excluded.cached_at;
	`)
	if err != nil {
		logger.Error("database", "users statement prepare failed", "count", len(users), "error", err)
		return err
	}
	defer stmt.Close()

	var errs []error
	for i := range users {
		user := &users[i]

		_, err := stmt.Exec(
			user.ID,
			user.Username,
			user.DisplayName,
			user.Description,
			user.Avatar,
			user.AvatarThumbhash,
			user.MlKemPublicKey,
			user.EcdhPublicKey,
			user.EdPublicKey,
			user.Date,
			time.Now().UTC(),
		)
		if err != nil {
			logger.Error("database", "user save failed", "user_id", user.ID, "error", err)
			errs = append(errs, fmt.Errorf("save user %s: %w", user.ID, err))
		}
	}

	if err := tx.Commit(); err != nil {
		logger.Error("database", "users commit failed", "count", len(users), "error", err)
		errs = append(errs, fmt.Errorf("commit users: %w", err))
	} else {
		logger.Info("database", "users saved", "count", len(users))
	}

	return errors.Join(errs...)
}

func (d *Database) GetUser(userID string) (*domain.User, error) {
	row := d.db.QueryRow(`
		SELECT id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, cached_at
		FROM users
		WHERE id = ?
	`, userID)

	var user domain.User

	err := row.Scan(&user.ID, &user.Username, &user.DisplayName, &user.Description, &user.Avatar, &user.AvatarThumbhash, &user.MlKemPublicKey, &user.EcdhPublicKey, &user.EdPublicKey, &user.Date, &user.CachedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		logger.Error("database", "user load failed", "user_id", userID, "error", err)
		return nil, err
	}

	return &user, nil
}
