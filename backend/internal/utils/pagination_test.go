package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetLimitOffsetDefaults(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/test", nil)

	limit, offset := GetLimitOffset(c, 20, 100)
	assert.Equal(t, 20, limit)
	assert.Equal(t, 0, offset)
}

func TestGetLimitOffsetCustom(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/test?limit=50&offset=10", nil)

	limit, offset := GetLimitOffset(c, 20, 100)
	assert.Equal(t, 50, limit)
	assert.Equal(t, 10, offset)
}

func TestGetLimitOffsetMaxCap(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/test?limit=500", nil)

	limit, offset := GetLimitOffset(c, 20, 100)
	assert.Equal(t, 100, limit) // capped
	assert.Equal(t, 0, offset)
}

