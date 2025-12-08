package students

import (
	"net/http"

	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type EnrollmentService struct {
	DB *gorm.DB
}

func NewEnrollmentService(db *gorm.DB) *EnrollmentService { return &EnrollmentService{DB: db} }

type CreateEnrollmentRequest struct {
	StudentID    string `json:"student_id" binding:"required"`
	SectionID    string `json:"section_id" binding:"required"`
	AcademicYear string `json:"academic_year" binding:"required"`
	Active       bool   `json:"active"`
}

func (s *EnrollmentService) CreateEnrollment(c *gin.Context) {
	var req CreateEnrollmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	en := models.Enrollment{
		StudentID:    req.StudentID,
		SectionID:    req.SectionID,
		AcademicYear: req.AcademicYear,
		Active:       req.Active,
	}

	if err := s.DB.Create(&en).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create enrollment"})
		return
	}

	c.JSON(http.StatusCreated, en)
}

func (s *EnrollmentService) ListEnrollments(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Enrollment
	if err := s.DB.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list enrollments"})
		return
	}
	c.JSON(http.StatusOK, items)
}
