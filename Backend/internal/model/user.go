package model

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user persisted in the users table.
// Password contains the stored password hash and is never serialized to JSON.
type User struct {
	ID          uuid.UUID  `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Password    string     `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	ModifiedAt  time.Time  `json:"modified_at"`
	Deleted     bool       `json:"deleted"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// UserProfile is the public projection returned by profile endpoints.
type UserProfile struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}
