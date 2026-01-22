package request

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestOffsetFromRequest_NoOffsetParameter(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	offset, err := OffsetFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, offset)
	assert.Equal(t, DefaultOffset, offset.GetOffset())
	assert.Equal(t, DefaultOffset, offset.GetDefault())
}

func TestOffsetFromRequest_ValidOffset(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected int
	}{
		{"zero offset", "0", 0},
		{"small offset", "10", 10},
		{"medium offset", "100", 100},
		{"large offset", "1000", 1000},
		{"very large offset", "10000", 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?offset="+tt.value, nil)

			offset, err := OffsetFromRequest(req)

			assert.NoError(t, err)
			assert.NotNil(t, offset)
			assert.Equal(t, tt.expected, offset.GetOffset())
		})
	}
}

func TestOffsetFromRequest_InvalidNumeric(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"non-numeric", "abc"},
		{"decimal", "12.5"},
		{"special chars", "10@#"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?offset="+tt.value, nil)

			offset, err := OffsetFromRequest(req)

			assert.NotNil(t, offset)
			assert.Equal(t, DefaultOffset, offset.GetOffset(), "should return default on error")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "expected offset to be numeric")
			assert.Contains(t, err.Error(), tt.value)
		})
	}
}

func TestOffsetFromRequest_NegativeOffset(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"negative", "-5"},
		{"large negative", "-100"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?offset="+tt.value, nil)

			offset, err := OffsetFromRequest(req)

			assert.NotNil(t, offset)
			assert.Equal(t, DefaultOffset, offset.GetOffset(), "should return default on error")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "expected offset to be non-negative")
		})
	}
}

func TestOffsetFromRequestWithDefaults_CustomDefault(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	offset, err := OffsetFromRequestWithDefaults(req, 50)

	assert.NoError(t, err)
	assert.NotNil(t, offset)
	assert.Equal(t, 50, offset.GetOffset())
	assert.Equal(t, 50, offset.GetDefault())
}

func TestOffsetFromGinContext_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		url            string
		expectedOffset int
		expectError    bool
	}{
		{"no offset", "/test", DefaultOffset, false},
		{"zero offset", "/test?offset=0", 0, false},
		{"valid offset", "/test?offset=50", 50, false},
		{"invalid offset", "/test?offset=abc", DefaultOffset, true},
		{"negative offset", "/test?offset=-10", DefaultOffset, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.url, nil)

			offset, err := OffsetFromGinContext(c)

			assert.NotNil(t, offset)
			assert.Equal(t, tt.expectedOffset, offset.GetOffset())

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOffsetFromGinContextWithDefaults_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test?offset=200", nil)

	offset, err := OffsetFromGinContextWithDefaults(c, 50)

	assert.NoError(t, err)
	assert.NotNil(t, offset)
	assert.Equal(t, 200, offset.GetOffset())
	assert.Equal(t, 50, offset.GetDefault())
}
