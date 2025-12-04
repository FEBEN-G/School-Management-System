package main

import (
	"fmt"
	"log"

	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
)

func main() {

	db, err := utils.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("Failed to migrate: %v", err)
	}

	// Check if admin already exists
	var count int64
	db.Model(&models.User{}).Where("email = ?", "admin@school.com").Count(&count)
	if count > 0 {
		fmt.Println("Admin user already exists!")
		return
	}

	// Create admin user
	password := "admin123"
	hash, err := utils.HashPassword(password, 0) // 0 uses bcrypt.DefaultCost
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	admin := models.User{
		Email:        "admin@school.com",
		FullName:     "System Administrator",
		Role:         "super_admin",
		PasswordHash: hash,
		IsActive:     true,
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("Failed to create admin: %v", err)
	}

	fmt.Printf("✅ Admin user created successfully!\n")
	fmt.Printf("   Email: admin@school.com\n")
	fmt.Printf("   Password: admin123\n")
	fmt.Printf("   Role: super_admin\n")
}

