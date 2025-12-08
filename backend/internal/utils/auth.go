package utils

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a plain password using bcrypt.
func HashPassword(password string, cost int) (string, error) {
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(bytes), err
}

// CheckPassword compares the hash with the plain password.
func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// Claims represents the JWT payload used across the system.
type Claims struct {
	UserID string `json:"sub"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateJWT creates a signed JWT with the provided ttl.
func GenerateJWT(userID, role string, ttl time.Duration) (string, error) {
	secret := []byte(getEnv("JWT_SECRET", "changeme"))
	if len(secret) == 0 {
		return "", errors.New("jwt secret not configured")
	}

	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// ValidateJWT parses and validates a token, returning Claims.
func ValidateJWT(tokenString string) (*Claims, error) {
	secret := []byte(getEnv("JWT_SECRET", "changeme"))
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// GetTokenTTL reads an environment variable (seconds) and returns duration.
func GetTokenTTL(envKey string, fallback int64) time.Duration {
	raw := os.Getenv(envKey)
	if raw == "" {
		return time.Duration(fallback) * time.Second
	}

	val, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Duration(fallback) * time.Second
	}

	return time.Duration(val) * time.Second
}

