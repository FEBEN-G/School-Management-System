package auth

import (
	"errors"
	"net/http"

	"github.com/FEBEN-G/School-Management-System/internal/utils"
	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Service contains auth-related business logic.
type Service struct {
	DB *gorm.DB
}

// NewService creates a new auth service.
func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

// LoginRequest is the payload for login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// TokenResponse is returned on successful login/refresh.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

// Login handles user authentication and token issuance.
func (s *Service) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	var user models.User
	if err := s.DB.Where("email = ? AND is_active = TRUE", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query user"})
		return
	}

	if err := utils.CheckPassword(user.PasswordHash, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	accessTTL := utils.GetTokenTTL("JWT_EXPIRY", 3600)
	refreshTTL := utils.GetTokenTTL("REFRESH_TOKEN_EXPIRY", 604800)

	access, err := utils.GenerateJWT(user.ID, user.Role, accessTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
		return
	}

	refresh, err := utils.GenerateJWT(user.ID, user.Role, refreshTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate refresh token"})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "bearer",
	})
}

// RefreshRequest is the payload for token refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh issues a new access token from a valid refresh token.
func (s *Service) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	claims, err := utils.ValidateJWT(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}

	accessTTL := utils.GetTokenTTL("JWT_EXPIRY", 3600)
	access, err := utils.GenerateJWT(claims.UserID, claims.Role, accessTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate access token"})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:  access,
		RefreshToken: req.RefreshToken,
		TokenType:    "bearer",
	})
}

// Logout is a placeholder for refresh token revocation logic.
func (s *Service) Logout(c *gin.Context) {
	// In a full implementation, you'd revoke the refresh token (e.g., in Redis).
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
