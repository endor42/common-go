package request

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/endor42/common-go/data"
	"github.com/endor42/common-go/data/validation"
	"github.com/gin-gonic/gin"
)

const (
	DefaultSortField     = ""    // No default sort field
	DefaultSortDirection = "ASC" // Default to ascending
)

// SortItem represents a single sort with its name/index for ordering
type SortItem struct {
	Name string     // Name or index of the sort (for ordering)
	Sort *data.Sort // The actual sort specification
}

// Sorts represents a collection of sort parameters
type Sorts struct {
	items []*SortItem
}

// GetSorts returns the slice of Sort objects in the correct order
func (s *Sorts) GetSorts() []*data.Sort {
	sorts := make([]*data.Sort, len(s.items))
	for i, item := range s.items {
		sorts[i] = item.Sort
	}
	return sorts
}

// GetItems returns the slice of SortItem objects with names
func (s *Sorts) GetItems() []*SortItem {
	return s.items
}

// IsEmpty returns true if no sorts are defined
func (s *Sorts) IsEmpty() bool {
	return len(s.items) == 0
}

// Count returns the number of sorts
func (s *Sorts) Count() int {
	return len(s.items)
}

// SortsFromRequest extracts and validates sort parameters from HTTP request
// Parses query parameter "sort[]" which can appear multiple times
// Returns Sorts with valid values (empty on error) and any validation errors
// Examples:
//   - ?sort[]=name-desc&sort[]=price → [{name, DESC}, {price, ASC}]
//   - ?sort[]=name:desc&sort[]=price-asc → [{name, DESC}, {price, ASC}]
//   - ?sort[]=name → [{name, ASC}]
func SortsFromRequest(r *http.Request) (*Sorts, error) {
	return SortsFromRequestWithDefaults(r, nil, nil)
}

// SortsFromRequestWithDefaults extracts sorts with default fallback and optional validation
// If no sort parameters provided, uses defaultSorts
// defaultSorts can be nil for no default sorting
// validator can be nil to skip field validation
// Supports both named and unnamed parameters:
//   - Named: ?sort[def]=name-asc&sort[abc]=created_at (ordered alphabetically by name)
//   - Unnamed: ?sort[]=name-asc&sort[]=created_at (auto-indexed as "0", "1", etc.)
func SortsFromRequestWithDefaults(r *http.Request, defaultSorts []*data.Sort, validator validation.FieldValidator) (*Sorts, error) {
	query := r.URL.Query()

	// Collect all sort parameters (both named and unnamed)
	sortMap := make(map[string]string)
	unnamedIndex := 0

	// Check for unnamed parameters: sort[]
	unnamedParams := query["sort[]"]
	for _, directive := range unnamedParams {
		// Auto-generate numeric index with zero-padding for proper alphabetical sorting
		name := fmt.Sprintf("%09d", unnamedIndex)
		sortMap[name] = directive
		unnamedIndex++
	}

	// Check for named parameters: sort[name]
	for key, values := range query {
		// Match pattern: sort[something]
		if strings.HasPrefix(key, "sort[") && strings.HasSuffix(key, "]") && key != "sort[]" {
			// Extract the name between brackets
			name := key[5 : len(key)-1]
			if len(values) > 0 {
				sortMap[name] = values[0] // Use first value if multiple
			}
		}
	}

	// If no sort parameters, use defaults
	if len(sortMap) == 0 {
		return defaultSortsToSorts(defaultSorts), nil
	}

	// Sort names alphabetically to ensure consistent ordering
	names := make([]string, 0, len(sortMap))
	for name := range sortMap {
		names = append(names, name)
	}
	sort.Strings(names)

	// Process sorts in alphabetical order by name
	items := make([]*SortItem, 0, len(names))
	var errors []string

	for i, name := range names {
		directive := sortMap[name]
		sortObj, err := DirectiveToDataSort(directive)
		if err != nil {
			// Add context: which sort name/index failed
			errors = append(errors, fmt.Sprintf("sort[%s] (%q): %s", name, directive, err.Error()))
			continue // Skip invalid sorts
		}

		// Validate field if validator is provided
		if validator != nil {
			if err := validator.ValidateSortField(sortObj.Field, i); err != nil {
				errors = append(errors, err.Error())
				continue // Skip invalid field
			}
		}

		items = append(items, &SortItem{
			Name: name,
			Sort: sortObj,
		})
	}

	// If we have errors, combine them
	var finalError error
	if len(errors) > 0 {
		finalError = fmt.Errorf("invalid sort parameters: %s", strings.Join(errors, "; "))
	}

	// If all sorts were invalid, return defaults
	if len(items) == 0 && finalError != nil {
		return defaultSortsToSorts(defaultSorts), finalError
	}

	return &Sorts{items: items}, finalError
}

// defaultSortsToSorts converts a slice of data.Sort to Sorts with auto-generated names
func defaultSortsToSorts(defaultSorts []*data.Sort) *Sorts {
	if defaultSorts == nil {
		return &Sorts{items: nil}
	}

	items := make([]*SortItem, len(defaultSorts))
	for i, s := range defaultSorts {
		items[i] = &SortItem{
			Name: fmt.Sprintf("%09d", i),
			Sort: s,
		}
	}
	return &Sorts{items: items}
}

// SortsFromGinContext is a convenience function for Gin framework
func SortsFromGinContext(c *gin.Context) (*Sorts, error) {
	return SortsFromRequest(c.Request)
}

// SortsFromGinContextWithDefaults extracts sorts from Gin context with defaults and optional validation
func SortsFromGinContextWithDefaults(c *gin.Context, defaultSorts []*data.Sort, validator validation.FieldValidator) (*Sorts, error) {
	return SortsFromRequestWithDefaults(c.Request, defaultSorts, validator)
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
