package request

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/endor42/common-go/data"
	"github.com/gin-gonic/gin"
)

const (
	DefaultSortField     = ""    // No default sort field
	DefaultSortDirection = "ASC" // Default to ascending
)

// Sorts represents a collection of sort parameters
type Sorts struct {
	sorts []*data.Sort
}

// GetSorts returns the slice of Sort objects
func (s *Sorts) GetSorts() []*data.Sort {
	return s.sorts
}

// IsEmpty returns true if no sorts are defined
func (s *Sorts) IsEmpty() bool {
	return len(s.sorts) == 0
}

// Count returns the number of sorts
func (s *Sorts) Count() int {
	return len(s.sorts)
}

// SortsFromRequest extracts and validates sort parameters from HTTP request
// Parses query parameter "sort[]" which can appear multiple times
// Returns Sorts with valid values (empty on error) and any validation errors
// Examples:
//   - ?sort[]=name-desc&sort[]=price → [{name, DESC}, {price, ASC}]
//   - ?sort[]=name:desc&sort[]=price-asc → [{name, DESC}, {price, ASC}]
//   - ?sort[]=name → [{name, ASC}]
func SortsFromRequest(r *http.Request) (*Sorts, error) {
	return SortsFromRequestWithDefaults(r, nil)
}

// SortsFromRequestWithDefaults extracts sorts with default fallback
// If no sort parameters provided, uses defaultSorts
// defaultSorts can be nil for no default sorting
func SortsFromRequestWithDefaults(r *http.Request, defaultSorts []*data.Sort) (*Sorts, error) {
	// Get all "sort[]" query parameters
	sortParams := r.URL.Query()["sort[]"]

	// If no sort parameters, use defaults
	if len(sortParams) == 0 {
		return &Sorts{sorts: defaultSorts}, nil
	}

	sorts := make([]*data.Sort, 0, len(sortParams))
	var errors []string

	for i, directive := range sortParams {
		sort, err := DirectiveToDataSort(directive)
		if err != nil {
			// Add context: which sort index failed
			errors = append(errors, fmt.Sprintf("sort[%d] (%q): %s", i, directive, err.Error()))
			continue // Skip invalid sorts
		}
		sorts = append(sorts, sort)
	}

	// If we have errors, combine them
	var finalError error
	if len(errors) > 0 {
		finalError = fmt.Errorf("invalid sort parameters: %s", strings.Join(errors, "; "))
	}

	// If all sorts were invalid, return defaults
	if len(sorts) == 0 && finalError != nil {
		return &Sorts{sorts: defaultSorts}, finalError
	}

	return &Sorts{sorts: sorts}, finalError
}

// SortsFromGinContext is a convenience function for Gin framework
func SortsFromGinContext(c *gin.Context) (*Sorts, error) {
	return SortsFromRequest(c.Request)
}

// SortsFromGinContextWithDefaults extracts sorts from Gin context with defaults
func SortsFromGinContextWithDefaults(c *gin.Context, defaultSorts []*data.Sort) (*Sorts, error) {
	return SortsFromRequestWithDefaults(c.Request, defaultSorts)
}

// DirectiveToDataSort converts a sort directive string to a data.Sort
// Supports both "-" and ":" as separators
// Direction is optional and defaults to ASC
// Examples:
//   - "name-desc" → Sort{Field: "name", Direction: "DESC"}
//   - "name:desc" → Sort{Field: "name", Direction: "DESC"}
//   - "price-asc" → Sort{Field: "price", Direction: "ASC"}
//   - "price" → Sort{Field: "price", Direction: "ASC"}
//   - "name-invalid" → error: "invalid sort direction: INVALID (must be ASC or DESC)"
func DirectiveToDataSort(directive string) (*data.Sort, error) {
	if directive == "" {
		return nil, fmt.Errorf("directive cannot be empty")
	}

	// Determine which separator is used
	separator := "-"
	if strings.Contains(directive, ":") {
		separator = ":"
	}

	// Split on separator
	parts := strings.Split(directive, separator)

	// If we have exactly 2 parts, validate the direction explicitly
	// This is stricter than data.NewSortFromString which treats invalid directions as field names
	if len(parts) == 2 {
		potentialDirection := strings.ToUpper(parts[1])
		if !data.IsValidSortDirection(potentialDirection) {
			return nil, fmt.Errorf("invalid sort direction: %s (must be ASC or DESC)", potentialDirection)
		}
	}

	// Normalize separator: replace colon with hyphen for data.NewSortFromString
	normalizedDirective := directive
	if separator == ":" {
		normalizedDirective = strings.Replace(directive, ":", "-", 1)
	}

	// Use existing data.NewSortFromString which handles:
	// - field-direction parsing
	// - direction defaulting to ASC
	// - case insensitive direction
	// - field names with hyphens (e.g., "created-at-desc")
	return data.NewSortFromString(normalizedDirective)
}
