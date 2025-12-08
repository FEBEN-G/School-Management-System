package main

import (
	"log"
	"os"

	"github.com/FEBEN-G/School-Management-System/internal/attendance"
	"github.com/FEBEN-G/School-Management-System/internal/auth"
	"github.com/FEBEN-G/School-Management-System/internal/classes"
	"github.com/FEBEN-G/School-Management-System/internal/exams"
	"github.com/FEBEN-G/School-Management-System/internal/grades"
	"github.com/FEBEN-G/School-Management-System/internal/students"
	"github.com/FEBEN-G/School-Management-System/internal/teachers"
	"github.com/FEBEN-G/School-Management-System/internal/users"
	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	// DB init
	db, err := utils.NewPostgresDB()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Migrations (Phase 3: core entities)
	if err := db.AutoMigrate(
		&models.User{},
		&models.Class{},
		&models.Section{},
		&models.Subject{},
		&models.Enrollment{},
		&models.Attendance{},
		&models.Exam{},
		&models.Mark{},
		&models.GradeScale{},
		&models.ReportArtifact{},
	); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	r := gin.Default()
	r.SetTrustedProxies(nil)

	// Simple health
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "School Management System API",
			"version": "0.2.0",
		})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "School Management System API v1",
				"modules": []string{
					"auth", "users", "students", "teachers", "classes",
					"attendance", "exams", "grades", "payments", "announcements", "sync",
				},
			})
		})

		authSvc := auth.NewService(db)
		userSvc := users.NewService(db)
		classSvc := classes.NewService(db)
		studentSvc := students.NewService(db)
		enrollSvc := students.NewEnrollmentService(db)
		teacherSvc := teachers.NewService(db)
		attendanceSvc := attendance.NewService(db)
		examSvc := exams.NewService(db)
		markSvc := grades.NewService(db)

		// Auth routes
		api.POST("/auth/login", authSvc.Login)
		api.POST("/auth/refresh", authSvc.Refresh)
		api.POST("/auth/logout", authSvc.Logout)

		// Protected admin routes
		admin := api.Group("")
		admin.Use(auth.AuthMiddleware(), auth.RequireRoles("super_admin", "school_admin"))
		{
			admin.GET("/users", userSvc.ListUsers)
			admin.POST("/users", userSvc.CreateUser)
			admin.GET("/users/:id", userSvc.GetUser)
			admin.PUT("/users/:id", userSvc.UpdateUser)
			admin.DELETE("/users/:id", userSvc.DeleteUser)

			// Classes, sections, subjects
			admin.POST("/classes", classSvc.CreateClass)
			admin.GET("/classes", classSvc.ListClasses)
			admin.POST("/sections", classSvc.CreateSection)
			admin.GET("/sections", classSvc.ListSections)
			admin.POST("/subjects", classSvc.CreateSubject)
			admin.GET("/subjects", classSvc.ListSubjects)

			// Students & Teachers
			admin.POST("/students", studentSvc.CreateStudent)
			admin.GET("/students", studentSvc.ListStudents)
			admin.POST("/enrollments", enrollSvc.CreateEnrollment)
			admin.GET("/enrollments", enrollSvc.ListEnrollments)
			admin.POST("/teachers", teacherSvc.CreateTeacher)
			admin.GET("/teachers", teacherSvc.ListTeachers)

			// Attendance bulk (admin/teacher)
			admin.POST("/attendance/bulk", attendanceSvc.BulkMarkAttendance)
		}

		// Teacher group: allow attendance bulk marking
		teacher := api.Group("")
		teacher.Use(auth.AuthMiddleware(), auth.RequireRoles("teacher", "super_admin", "school_admin"))
		{
			teacher.POST("/attendance/bulk", attendanceSvc.BulkMarkAttendance)
		}

		// Exams & Marks (admin; extend to teachers if needed)
		examsGroup := api.Group("")
		examsGroup.Use(auth.AuthMiddleware(), auth.RequireRoles("super_admin", "school_admin"))
		{
			examsGroup.POST("/exams", examSvc.CreateExam)
			examsGroup.GET("/exams", examSvc.ListExams)

			examsGroup.POST("/marks", markSvc.CreateMark)
			examsGroup.POST("/marks/bulk", markSvc.BulkCreateMarks)
			examsGroup.GET("/marks", markSvc.ListMarks)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
