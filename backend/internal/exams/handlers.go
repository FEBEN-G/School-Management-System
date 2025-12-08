package exams

import (
	"net/http"
	"time"

	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

type CreateExamRequest struct {
	Name      string `json:"name" binding:"required"`
	Term      string `json:"term" binding:"required"`
	StartDate string `json:"start_date" binding:"required"` // YYYY-MM-DD
	EndDate   string `json:"end_date" binding:"required"`   // YYYY-MM-DD
}

func (s *Service) CreateExam(c *gin.Context) {
	var req CreateExamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date"})
		return
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date"})
		return
	}

	exam := models.Exam{
		Name:      req.Name,
		Term:      req.Term,
		StartDate: start,
		EndDate:   end,
	}
	if err := s.DB.Create(&exam).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create exam"})
		return
	}
	c.JSON(http.StatusCreated, exam)
}

func (s *Service) ListExams(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Exam
	if err := s.DB.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list exams"})
		return
	}
	c.JSON(http.StatusOK, items)
}
