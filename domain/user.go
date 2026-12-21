package domain

import "time"

type User struct {
	ID              string    `db:"id" json:"id"`
	Username        string    `db:"username" json:"username"`
	DisplayName     *string   `db:"display_name" json:"display_name"`
	Description     *string   `db:"description" json:"description"`
	Avatar          *string   `db:"avatar" json:"avatar"`
	AvatarThumbhash *string   `db:"avatar_thumbhash" json:"avatar_thumbhash"`
	MlKemPublicKey  string    `db:"ml_kem_public_key" json:"ml_kem768_public_key"`
	EcdhPublicKey   string    `db:"ecdh_public_key" json:"x448_public_key"`
	EdPublicKey     string    `db:"ed_public_key" json:"ed448_public_key"`
	Date            time.Time `db:"date" json:"date"`
	CachedAt        time.Time `db:"cached_at" json:"-"`
	IsBlocked       bool      `db:"-" json:"is_blocked"`
}

type EditUserRequest struct {
	Username    *string `json:"username,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type EditUserResponse struct {
	Success bool `json:"success"`
	User    User `json:"user"`
}

type UserBlockState struct {
	UserID    string `json:"user_id"`
	IsBlocked bool   `json:"is_blocked"`
}

type SuccessResponse struct {
	Success bool `json:"success"`
}

type ReportRequest struct {
	UserID  string  `json:"user_id"`
	Reason  string  `json:"reason"`
	Details *string `json:"details,omitempty"`
}
