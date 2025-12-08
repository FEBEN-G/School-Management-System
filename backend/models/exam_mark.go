package models

import "time"

// Exam represents an exam event (term/assessment).
type Exam struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name      string    `gorm:"size:128" json:"name"`
	Term      string    `gorm:"size:64" json:"term"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Mark represents a student's mark for a subject in an exam.
type Mark struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ExamID    string    `gorm:"type:uuid;index" json:"exam_id"`
	SubjectID string    `gorm:"type:uuid;index" json:"subject_id"`
	StudentID string    `gorm:"type:uuid;index" json:"student_id"`
	Total     float64   `json:"total"`
	Obtained  float64   `json:"obtained"`
	Grade     string    `gorm:"size:8" json:"grade"`
	CreatedAt time.Time `json:"created_at"`
}
