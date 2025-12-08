package attendance

import (
	"net/http"
	"time"

	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service { return &Service{DB: db} }

type BulkEntry struct {
	EnrollmentID string `json:"enrollment_id" binding:"required"`
	Status       string `json:"status" binding:"required"` // present/absent/late/leave
	Remark       string `json:"remark"`
}

type BulkRequest struct {
	SectionID string      `json:"section_id" binding:"required"`
	Date      string      `json:"date" binding:"required"` // YYYY-MM-DD
	Entries   []BulkEntry `json:"entries" binding:"required"`
}

// BulkMarkAttendance allows a teacher/admin to mark attendance for a section.
func (s *Service) BulkMarkAttendance(c *gin.Context) {
	var req BulkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	parsedDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	// MarkedBy from JWT context if available
	markedBy := ""
	if v, ok := c.Get("user_id"); ok {
		if id, ok2 := v.(string); ok2 {
			markedBy = id
		}
	}

	// Simple insert for each entry (can be optimized/batched)
	for _, e := range req.Entries {
		row := models.Attendance{
			EnrollmentID: e.EnrollmentID,
			Date:         parsedDate,
			Status:       e.Status,
			Remark:       e.Remark,
			MarkedBy:     markedBy,
			MarkedAt:     time.Now(),
		}
		if err := s.DB.Create(&row).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save attendance"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "attendance recorded"})
}
