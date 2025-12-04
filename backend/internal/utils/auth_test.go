package utils

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret", 0)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	
	// Test correct password
	assert.NoError(t, CheckPassword(hash, "secret"))
	
	// Test wrong password
	assert.Error(t, CheckPassword(hash, "wrong"))
}

func TestGenerateAndValidateJWT(t *testing.T) {
	// Set JWT secret for testing
	os.Setenv("JWT_SECRET", "test-secret-key-for-jwt-generation")
	defer os.Unsetenv("JWT_SECRET")
	
	token, err := GenerateJWT("user-id-123", "teacher", time.Minute)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := ValidateJWT(token)
	assert.NoError(t, err)
	assert.Equal(t, "user-id-123", claims.UserID)
	assert.Equal(t, "teacher", claims.Role)
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key-for-jwt-generation")
	defer os.Unsetenv("JWT_SECRET")
	
	_, err := ValidateJWT("invalid.token.here")
	assert.Error(t, err)
}

func TestGetTokenTTL(t *testing.T) {
	// Test with environment variable
	os.Setenv("TEST_TTL", "7200")
	defer os.Unsetenv("TEST_TTL")
	
	ttl := GetTokenTTL("TEST_TTL", 3600)
	assert.Equal(t, 2*time.Hour, ttl)
	
	// Test with fallback
	ttl = GetTokenTTL("NON_EXISTENT", 1800)
	assert.Equal(t, 30*time.Minute, ttl)
}
