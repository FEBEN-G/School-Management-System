package models

import "time"

// ReportArtifact stores generated report metadata (e.g., PDF URLs).
type ReportArtifact struct {
	ID          string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	StudentID   string    `gorm:"type:uuid;index" json:"student_id"`
	ExamID      string    `gorm:"type:uuid;index" json:"exam_id"`
	URL         string    `gorm:"size:512" json:"url"`
	GeneratedAt time.Time `json:"generated_at"`
	CreatedAt   time.Time `json:"created_at"`
}
