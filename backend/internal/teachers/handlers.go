package teachers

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

type CreateTeacherRequest struct {
	UserID           string `json:"user_id"` // optional if creating a new account
	EmployeeNo       string `json:"employee_no"`
	HireDate         string `json:"hire_date"`
	SubjectSpecialty string `json:"subject_specialty"`
	FullName         string `json:"full_name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Password         string `json:"password"`
}

func (s *Service) CreateTeacher(c *gin.Context) {
	var req CreateTeacherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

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
			Role:         "teacher",
			PasswordHash: hash,
			IsActive:     true,
		}
		if err := s.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		userID = user.ID
	}

	teacher := models.Teacher{
		UserID:           userID,
		EmployeeNo:       req.EmployeeNo,
		HireDate:         req.HireDate,
		SubjectSpecialty: req.SubjectSpecialty,
	}

	if err := s.DB.Create(&teacher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create teacher"})
		return
	}

	c.JSON(http.StatusCreated, teacher)
}

func (s *Service) ListTeachers(c *gin.Context) {
	limit, offset := utils.GetLimitOffset(c, 20, 100)
	var items []models.Teacher
	if err := s.DB.Limit(limit).Offset(offset).Preload("User").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list teachers"})
		return
	}
	c.JSON(http.StatusOK, items)
}
