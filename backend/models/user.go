package models

import "time"

// User represents an application user.
// Matches the users table defined in the Phase 2 spec.
type User struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email        string    `gorm:"size:255;uniqueIndex" json:"email"`
	Phone        string    `gorm:"size:32" json:"phone"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	FullName     string    `gorm:"size:255" json:"full_name"`
	Role         string    `gorm:"size:50;index" json:"role"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	TwoFAMethod  string    `gorm:"size:16" json:"twofa_method"` // 'totp' | 'sms' | ''
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
