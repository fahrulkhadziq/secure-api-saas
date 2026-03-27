package model

import "time"

// User is the user model for authentication and profile.
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `gorm:"uniqueIndex;size:255" json:"email"`
	Password  string    `json:"-"`
	Name      string    `gorm:"size:128" json:"name"`
	TenantID  uint      `gorm:"index" json:"tenant_id"`
}
