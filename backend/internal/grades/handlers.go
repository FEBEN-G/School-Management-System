package grades

import (
	"net/http"

	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

type CreateMarkRequest struct {
	ExamID    string  `json:"exam_id" binding:"required"`
	SubjectID string  `json:"subject_id" binding:"required"`
	StudentID string  `json:"student_id" binding:"required"`
	Total     float64 `json:"total" binding:"required"`
	Obtained  float64 `json:"obtained" binding:"required"`
	Grade     string  `json:"grade"` // optional; could be computed
}

// CreateMark creates a single mark.
func (s *Service) CreateMark(c *gin.Context) {
	var req CreateMarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	grade := req.Grade
	if grade == "" && req.Total > 0 {
		var scales []models.GradeScale
		if err := s.DB.Order("min_score desc").Find(&scales).Error; err == nil && len(scales) > 0 {
			percent := (req.Obtained / req.Total) * 100
			grade = computeGradeFromScales(percent, scales)
		}
	}

	m := models.Mark{
		ExamID:    req.ExamID,
		SubjectID: req.SubjectID,
		StudentID: req.StudentID,
		Total:     req.Total,
		Obtained:  req.Obtained,
		Grade:     grade,
	}

	if err := s.DB.Create(&m).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create mark"})
		return
	}

	c.JSON(http.StatusCreated, m)
}

// BulkCreateMarks allows uploading multiple marks.
type BulkMarkRequest struct {
	Items []CreateMarkRequest `json:"items" binding:"required"`
}

func (s *Service) BulkCreateMarks(c *gin.Context) {
	var req BulkMarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Load grade scales once
	var scales []models.GradeScale
	_ = s.DB.Order("min_score desc").Find(&scales).Error

	rows := make([]models.Mark, 0, len(req.Items))
	for _, it := range req.Items {
		grade := it.Grade
		if grade == "" && it.Total > 0 && len(scales) > 0 {
			percent := (it.Obtained / it.Total) * 100
			grade = computeGradeFromScales(percent, scales)
		}

		rows = append(rows, models.Mark{
			ExamID:    it.ExamID,
			SubjectID: it.SubjectID,
			StudentID: it.StudentID,
			Total:     it.Total,
			Obtained:  it.Obtained,
			Grade:     grade,
		})
	}

	if err := s.DB.Create(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create marks"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"created": len(rows)})
}

// ListMarks returns marks with pagination.
func (s *Service) ListMarks(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 50, 500)

	var marks []models.Mark
	if err := s.DB.Limit(limit).Offset(offset).Find(&marks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list marks"})
		return
	}
	c.JSON(http.StatusOK, marks)
}
