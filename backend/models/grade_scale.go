package models

import "time"

// GradeScale maps score ranges to grade letters.
type GradeScale struct {
	ID          string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	MinScore    float64   `json:"min_score"`
	MaxScore    float64   `json:"max_score"`
	GradeLetter string    `gorm:"size:8" json:"grade_letter"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
