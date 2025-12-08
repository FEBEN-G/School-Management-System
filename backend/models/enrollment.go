package models

import "time"

// Enrollment links a student to a section for an academic year.
type Enrollment struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	StudentID    string    `gorm:"type:uuid;index" json:"student_id"`
	SectionID    string    `gorm:"type:uuid;index" json:"section_id"`
	AcademicYear string    `gorm:"size:16;index" json:"academic_year"`
	EnrolledOn   time.Time `gorm:"default:now()" json:"enrolled_on"`
	Active       bool      `gorm:"default:true" json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
