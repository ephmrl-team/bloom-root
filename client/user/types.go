package user

import (
	"time"
)

const userCacheTTL = 5 * time.Minute

type EditRequest struct {
	Username    string
	HasUsername bool

	DisplayName    string
	HasDisplayName bool

	Description    string
	HasDescription bool
}
