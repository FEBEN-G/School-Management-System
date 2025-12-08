package models

import "time"

// Attendance captures daily attendance for an enrollment.
type Attendance struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EnrollmentID string    `gorm:"type:uuid;index" json:"enrollment_id"`
	Date         time.Time `gorm:"type:date;index" json:"date"`
	Status       string    `gorm:"size:16" json:"status"`            // present/absent/late/leave
	MarkedBy     string    `gorm:"type:uuid;index" json:"marked_by"` // user id (teacher)
	MarkedAt     time.Time `gorm:"default:now()" json:"marked_at"`
	Remark       string    `gorm:"type:text" json:"remark"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
