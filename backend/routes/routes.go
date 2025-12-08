package routes

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
// Phase 2+: Routes will be added as modules are implemented

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// Module routes will be added here:
		// - authRoutes(api)
		// - userRoutes(api)
		// - studentRoutes(api)
		// - teacherRoutes(api)
		// - classRoutes(api)
		// - attendanceRoutes(api)
		// - examRoutes(api)
		// - gradeRoutes(api)
		// - paymentRoutes(api)
		// - announcementRoutes(api)
		// - syncRoutes(api)
	}
}



