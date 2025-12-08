package students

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

type CreateStudentRequest struct {
	UserID           string `json:"user_id"` // optional if created via admin
	SchoolID         string `json:"school_id"`
	AdmissionNo      string `json:"admission_no"`
	DOB              string `json:"dob"`
	Gender           string `json:"gender"`
	EnrollmentYear   int    `json:"enrollment_year"`
	CurrentSectionID string `json:"current_section_id"`
	FullName         string `json:"full_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Password         string `json:"password"`
}

func (s *Service) CreateStudent(c *gin.Context) {
	var req CreateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Create user if not provided
	userID := req.UserID
	if userID == "" {
		hash, err := utils.HashPassword(req.Password, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}
		user := models.User{
			Email:        req.Email,
			Phone:        req.Phone,
			FullName:     req.FullName,
			Role:         "student",
			PasswordHash: hash,
			IsActive:     true,
		}
		if err := s.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		userID = user.ID
	}

	student := models.Student{
		UserID:           userID,
		SchoolID:         req.SchoolID,
		AdmissionNo:      req.AdmissionNo,
		DOB:              req.DOB,
		Gender:           req.Gender,
		EnrollmentYear:   req.EnrollmentYear,
		CurrentSectionID: req.CurrentSectionID,
	}

	if err := s.DB.Create(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create student"})
		return
	}

	c.JSON(http.StatusCreated, student)
}

func (s *Service) ListStudents(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Student
	if err := s.DB.Limit(limit).Offset(offset).Preload("User").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list students"})
		return
	}
	c.JSON(http.StatusOK, items)
}
