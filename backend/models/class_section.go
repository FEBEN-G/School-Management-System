package models

import "time"

// Class represents an academic class (e.g., Grade 1, Grade 2).
type Class struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name      string    `gorm:"size:64;uniqueIndex" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Section belongs to a Class (e.g., Grade 1 - A).
type Section struct {
	ID                string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ClassID           string    `gorm:"type:uuid;index" json:"class_id"`
	Name              string    `gorm:"size:32" json:"name"`
	HomeroomTeacherID string    `gorm:"type:uuid;index" json:"homeroom_teacher_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Subject represents an academic subject (e.g., Math, English).
type Subject struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name      string    `gorm:"size:128;uniqueIndex" json:"name"`
	Code      string    `gorm:"size:32;uniqueIndex" json:"code"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
