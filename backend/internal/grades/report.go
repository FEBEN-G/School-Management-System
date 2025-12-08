package grades

import (
	"time"

	"github.com/FEBEN-G/School-Management-System/models"
	"gorm.io/gorm"
)

// GenerateReportStub simulates report generation and stores a placeholder artifact.
func GenerateReportStub(db *gorm.DB, studentID, examID string) (*models.ReportArtifact, error) {
	artifact := models.ReportArtifact{
		StudentID:   studentID,
		ExamID:      examID,
		URL:         "s3://reports/placeholder.pdf", // TODO: replace with actual PDF generation and upload
		GeneratedAt: time.Now(),
	}
	if err := db.Create(&artifact).Error; err != nil {
		return nil, err
	}
	return &artifact, nil
}
