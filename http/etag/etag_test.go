package etag

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGenerateMD5(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected string
	}{
		{
			name:     "simple string",
			data:     []byte("hello world"),
			expected: `"5eb63bbbe01eeed093cb22bb8f5acdc3"`,
		},
		{
			name:     "empty string",
			data:     []byte(""),
			expected: `"d41d8cd98f00b204e9800998ecf8427e"`,
		},
		{
			name:     "json data",
			data:     []byte(`{"code":200,"status":"OK"}`),
			expected: `"187af20e9404938e7613e572eedbab11"`,
		},
		{
			name:     "same data produces same ETag",
			data:     []byte("test"),
			expected: `"098f6bcd4621d373cade4e832627b4f6"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateMD5(tt.data)
			assert.Equal(t, tt.expected, result)

			// Verify ETag is quoted
			assert.True(t, len(result) > 2)
			assert.Equal(t, byte('"'), result[0])
			assert.Equal(t, byte('"'), result[len(result)-1])
		})
	}
}

func TestGenerateMD5_Consistency(t *testing.T) {
	data := []byte("test data for consistency")

	etag1 := GenerateMD5(data)
	etag2 := GenerateMD5(data)

	assert.Equal(t, etag1, etag2, "Same data should produce identical ETags")
}

func TestMatches(t *testing.T) {
	tests := []struct {
		name        string
		ifNoneMatch string
		etag        string
		expectMatch bool
	}{
		{
			name:        "exact match",
			ifNoneMatch: `"abc123"`,
			etag:        `"abc123"`,
			expectMatch: true,
		},
		{
			name:        "no match",
			ifNoneMatch: `"abc123"`,
			etag:        `"def456"`,
			expectMatch: false,
		},
		{
			name:        "wildcard matches any",
			ifNoneMatch: "*",
			etag:        `"anything"`,
			expectMatch: true,
		},
		{
			name:        "multiple ETags - first matches",
			ifNoneMatch: `"abc123", "def456"`,
			etag:        `"abc123"`,
			expectMatch: true,
		},
		{
			name:        "multiple ETags - second matches",
			ifNoneMatch: `"abc123", "def456"`,
			etag:        `"def456"`,
			expectMatch: true,
		},
		{
			name:        "multiple ETags - no match",
			ifNoneMatch: `"abc123", "def456"`,
			etag:        `"xyz789"`,
			expectMatch: false,
		},
		{
			name:        "weak ETag in If-None-Match",
			ifNoneMatch: `W/"abc123"`,
			etag:        `"abc123"`,
			expectMatch: true,
		},
		{
			name:        "weak ETag in current",
			ifNoneMatch: `"abc123"`,
			etag:        `W/"abc123"`,
			expectMatch: true,
		},
		{
			name:        "both weak ETags",
			ifNoneMatch: `W/"abc123"`,
			etag:        `W/"abc123"`,
			expectMatch: true,
		},
		{
			name:        "empty If-None-Match",
			ifNoneMatch: "",
			etag:        `"abc123"`,
			expectMatch: false,
		},
		{
			name:        "empty ETag",
			ifNoneMatch: `"abc123"`,
			etag:        "",
			expectMatch: false,
		},
		{
			name:        "whitespace handling",
			ifNoneMatch: `  "abc123"  ,  "def456"  `,
			etag:        `"def456"`,
			expectMatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Matches(tt.ifNoneMatch, tt.etag)
			assert.Equal(t, tt.expectMatch, result)
		})
	}
}

func TestCheckAndRespond(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("ETag matches - returns 304", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test", nil)
		c.Request.Header.Set("If-None-Match", `"abc123"`)

		result := CheckAndRespond(c, `"abc123"`)

		assert.True(t, result, "Should return true when ETag matches")
		assert.Equal(t, http.StatusNotModified, w.Code)
		assert.Equal(t, `"abc123"`, w.Header().Get("ETag"))
	})

	t.Run("ETag doesn't match - returns false", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test", nil)
		c.Request.Header.Set("If-None-Match", `"abc123"`)

		result := CheckAndRespond(c, `"def456"`)

		assert.False(t, result, "Should return false when ETag doesn't match")
		assert.Equal(t, `"def456"`, w.Header().Get("ETag"))
	})

	t.Run("No If-None-Match header - returns false", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test", nil)

		result := CheckAndRespond(c, `"abc123"`)

		assert.False(t, result, "Should return false when no If-None-Match header")
		assert.Equal(t, `"abc123"`, w.Header().Get("ETag"))
	})

	t.Run("Empty ETag - returns false", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/test", nil)
		c.Request.Header.Set("If-None-Match", `"abc123"`)

		result := CheckAndRespond(c, "")

		assert.False(t, result, "Should return false when ETag is empty")
		assert.Empty(t, w.Header().Get("ETag"))
	})
}

func TestSetETag(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("sets ETag header", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		SetETag(c, `"abc123"`)

		assert.Equal(t, `"abc123"`, w.Header().Get("ETag"))
	})

	t.Run("empty ETag - doesn't set header", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		SetETag(c, "")

		assert.Empty(t, w.Header().Get("ETag"))
	})
}

func TestNormalizeETag(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "strong ETag unchanged",
			input:    `"abc123"`,
			expected: `"abc123"`,
		},
		{
			name:     "weak ETag - uppercase W",
			input:    `W/"abc123"`,
			expected: `"abc123"`,
		},
		{
			name:     "weak ETag - lowercase w",
			input:    `w/"abc123"`,
			expected: `"abc123"`,
		},
		{
			name:     "with whitespace",
			input:    `  W/"abc123"  `,
			expected: `"abc123"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeETag(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
