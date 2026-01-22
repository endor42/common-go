package request

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestFromRequest_NoLimitParameter(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	limit, err := LimitFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, limit)
	assert.Equal(t, DefaultLimit, limit.GetLimit())
	assert.Equal(t, DefaultLimit, limit.GetDefault())
	assert.Equal(t, DefaultMaxLimit, limit.GetMax())
}

func TestFromRequest_ValidLimit(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected int
	}{
		{"small limit", "10", 10},
		{"default limit", "100", 100},
		{"large limit", "500", 500},
		{"max limit", "1000", 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?limit="+tt.value, nil)

			limit, err := LimitFromRequest(req)

			assert.NoError(t, err)
			assert.NotNil(t, limit)
			assert.Equal(t, tt.expected, limit.GetLimit())
		})
	}
}

func TestFromRequest_InvalidNumeric(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"non-numeric", "abc"},
		{"decimal", "12.5"},
		{"special chars", "10@#"},
		{"empty string", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?limit="+tt.value, nil)

			limit, err := LimitFromRequest(req)

			assert.NotNil(t, limit)
			assert.Equal(t, DefaultLimit, limit.GetLimit(), "should return default on error")

			if tt.value == "" {
				assert.NoError(t, err, "empty string should not be an error")
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "expected limit to be numeric")
			}
		})
	}
}

func TestFromRequest_NegativeLimit(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"negative", "-5"},
		{"large negative", "-100"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test?limit="+tt.value, nil)

			limit, err := LimitFromRequest(req)

			assert.NotNil(t, limit)
			assert.Equal(t, DefaultLimit, limit.GetLimit(), "should return default on error")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "expected limit to be positive")
		})
	}
}

func TestFromRequest_ZeroLimit(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?limit=0", nil)

	limit, err := LimitFromRequest(req)

	assert.NotNil(t, limit)
	assert.Equal(t, DefaultLimit, limit.GetLimit(), "should return default on error")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expected limit to be positive")
}

func TestFromRequest_ExceedsMax(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?limit=5000", nil)

	limit, err := LimitFromRequest(req)

	assert.NotNil(t, limit)
	assert.Equal(t, DefaultMaxLimit, limit.GetLimit(), "should cap to max limit")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "limit exceeds maximum")
	assert.Contains(t, err.Error(), "5000")
	assert.Contains(t, err.Error(), "1000")
}

func TestFromRequestWithDefaults_CustomDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	limit, err := LimitFromRequestWithDefaults(req, 50, 500)

	assert.NoError(t, err)
	assert.NotNil(t, limit)
	assert.Equal(t, 50, limit.GetLimit())
	assert.Equal(t, 50, limit.GetDefault())
	assert.Equal(t, 500, limit.GetMax())
}

func TestFromRequestWithDefaults_NoMaxLimit(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?limit=10000", nil)

	limit, err := LimitFromRequestWithDefaults(req, 100, NoMaxLimit)

	assert.NoError(t, err)
	assert.NotNil(t, limit)
	assert.Equal(t, 10000, limit.GetLimit(), "should allow any limit when max is 0")
	assert.Equal(t, NoMaxLimit, limit.GetMax())
}

func TestFromGinContext_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name          string
		url           string
		expectedLimit int
		expectError   bool
	}{
		{"no limit", "/test", DefaultLimit, false},
		{"valid limit", "/test?limit=50", 50, false},
		{"invalid limit", "/test?limit=abc", DefaultLimit, true},
		{"exceeds max", "/test?limit=2000", DefaultMaxLimit, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.url, nil)

			limit, err := LimitFromGinContext(c)

			assert.NotNil(t, limit)
			assert.Equal(t, tt.expectedLimit, limit.GetLimit())

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestFromGinContextWithDefaults_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test?limit=200", nil)

	limit, err := LimitFromGinContextWithDefaults(c, 50, 500)

	assert.NoError(t, err)
	assert.NotNil(t, limit)
	assert.Equal(t, 200, limit.GetLimit())
	assert.Equal(t, 50, limit.GetDefault())
	assert.Equal(t, 500, limit.GetMax())
}
