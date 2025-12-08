package models

import "time"

// Student represents a student profile.
type Student struct {
	ID               string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID           string    `gorm:"type:uuid;index" json:"user_id"`
	SchoolID         string    `gorm:"type:uuid;index" json:"school_id"`
	AdmissionNo      string    `gorm:"size:64;uniqueIndex" json:"admission_no"`
	DOB              string    `gorm:"size:16" json:"dob"`
	Gender           string    `gorm:"size:16" json:"gender"`
	EnrollmentYear   int       `json:"enrollment_year"`
	CurrentSectionID string    `gorm:"type:uuid;index" json:"current_section_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Teacher represents a teacher profile.
type Teacher struct {
	ID               string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID           string    `gorm:"type:uuid;index" json:"user_id"`
	EmployeeNo       string    `gorm:"size:64;uniqueIndex" json:"employee_no"`
	HireDate         string    `gorm:"size:16" json:"hire_date"`
	SubjectSpecialty string    `gorm:"size:255" json:"subject_specialty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
