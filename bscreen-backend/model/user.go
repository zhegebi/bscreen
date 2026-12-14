package model

import "time"

// gorm will generate ID and CreatedAt automatically
// PasswordHash will not be passed to the frontend due to the json tag
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;size:32;not null" json:"username"`
	PasswordHash string    `gorm:"not null" json:"-"`
	DisplayName  string    `gorm:"size:32" json:"display_name"`
	CreatedAt    time.Time `json:"created_at"`
}
