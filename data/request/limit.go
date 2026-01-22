package request

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultLimit    = 100
	DefaultMaxLimit = 1000
	NoMaxLimit      = 0
)

// Limit represents pagination limit parameter
type Limit struct {
	value    int
	max      int
	default_ int
}

// GetLimit returns the current limit value
func (l *Limit) GetLimit() int {
	return l.value
}

// GetMax returns the maximum allowed limit
func (l *Limit) GetMax() int {
	return l.max
}

// GetDefault returns the default limit
func (l *Limit) GetDefault() int {
	return l.default_
}

// LimitFromRequest extracts and validates limit from HTTP request query parameters
// Uses default limit of 100 and max limit of 1000
// Returns Limit with valid value (default on error) and any validation error
func LimitFromRequest(r *http.Request) (*Limit, error) {
	return LimitFromRequestWithDefaults(r, DefaultLimit, DefaultMaxLimit)
}

// LimitFromRequestWithDefaults extracts limit with custom default and max values
// Returns Limit with valid value (default on error) and any validation error
func LimitFromRequestWithDefaults(r *http.Request, defaultLimit, maxLimit int) (*Limit, error) {
	limit := &Limit{
		value:    defaultLimit,
		max:      maxLimit,
		default_: defaultLimit,
	}

	limitStr := r.URL.Query().Get("limit")

	// No limit parameter provided - use default
	if limitStr == "" {
		return limit, nil
	}

	// Parse limit
	limitValue, err := strconv.Atoi(limitStr)
	if err != nil {
		// Return default value with error
		return limit, fmt.Errorf("expected limit to be numeric, got '%s'", limitStr)
	}

	// Validate limit is positive
	if limitValue <= 0 {
		// Return default value with error
		return limit, fmt.Errorf("expected limit to be positive, got %d", limitValue)
	}

	// Enforce max limit (if set, 0 means no limit)
	if maxLimit > 0 && limitValue > maxLimit {
		limit.value = maxLimit
		return limit, fmt.Errorf("limit exceeds maximum of %d, got %d (using %d)", maxLimit, limitValue, maxLimit)
	}

	limit.value = limitValue
	return limit, nil
}

// LimitFromGinContext is a convenience function for Gin framework
// Extracts limit from Gin context with default settings
func LimitFromGinContext(c *gin.Context) (*Limit, error) {
	return LimitFromRequest(c.Request)
}

// LimitFromGinContextWithDefaults extracts limit from Gin context with custom defaults
func LimitFromGinContextWithDefaults(c *gin.Context, defaultLimit, maxLimit int) (*Limit, error) {
	return LimitFromRequestWithDefaults(c.Request, defaultLimit, maxLimit)
}
