package classes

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

// Classes
func (s *Service) CreateClass(c *gin.Context) {
	var req models.Class
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := s.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create class"})
		return
	}
	c.JSON(http.StatusCreated, req)
}

func (s *Service) ListClasses(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Class
	if err := s.DB.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list classes"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Sections
func (s *Service) CreateSection(c *gin.Context) {
	var req models.Section
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := s.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create section"})
		return
	}
	c.JSON(http.StatusCreated, req)
}

func (s *Service) ListSections(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Section
	if err := s.DB.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list sections"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Subjects
func (s *Service) CreateSubject(c *gin.Context) {
	var req models.Subject
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := s.DB.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create subject"})
		return
	}
	c.JSON(http.StatusCreated, req)
}

func (s *Service) ListSubjects(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Subject
	if err := s.DB.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list subjects"})
		return
	}
	c.JSON(http.StatusOK, items)
}
