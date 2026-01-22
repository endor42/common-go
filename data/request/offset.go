package request

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultOffset = 0
)

// Offset represents pagination offset parameter
type Offset struct {
	value    int
	default_ int
}

// GetOffset returns the current offset value
func (o *Offset) GetOffset() int {
	return o.value
}

// GetDefault returns the default offset
func (o *Offset) GetDefault() int {
	return o.default_
}

// OffsetFromRequest extracts and validates offset from HTTP request query parameters
// Uses default offset of 0
// Returns Offset with valid value (default on error) and any validation error
func OffsetFromRequest(r *http.Request) (*Offset, error) {
	return OffsetFromRequestWithDefaults(r, DefaultOffset)
}

// OffsetFromRequestWithDefaults extracts offset with custom default value
// Returns Offset with valid value (default on error) and any validation error
func OffsetFromRequestWithDefaults(r *http.Request, defaultOffset int) (*Offset, error) {
	offset := &Offset{
		value:    defaultOffset,
		default_: defaultOffset,
	}

	offsetStr := r.URL.Query().Get("offset")

	// No offset parameter provided - use default
	if offsetStr == "" {
		return offset, nil
	}

	// Parse offset
	offsetValue, err := strconv.Atoi(offsetStr)
	if err != nil {
		// Return default value with error
		return offset, fmt.Errorf("expected offset to be numeric, got '%s'", offsetStr)
	}

	// Validate offset is non-negative
	if offsetValue < 0 {
		// Return default value with error
		return offset, fmt.Errorf("expected offset to be non-negative, got %d", offsetValue)
	}

	offset.value = offsetValue
	return offset, nil
}

// OffsetFromGinContext is a convenience function for Gin framework
// Extracts offset from Gin context with default settings
func OffsetFromGinContext(c *gin.Context) (*Offset, error) {
	return OffsetFromRequest(c.Request)
}

// OffsetFromGinContextWithDefaults extracts offset from Gin context with custom default
func OffsetFromGinContextWithDefaults(c *gin.Context, defaultOffset int) (*Offset, error) {
	return OffsetFromRequestWithDefaults(c.Request, defaultOffset)
}
