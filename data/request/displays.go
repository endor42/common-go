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

// DisplayItem represents a single display with its name/index for ordering
type DisplayItem struct {
	Name    string        // Name or index of the display (for ordering)
	Display *data.Display // The actual display specification
}

// Displays represents a collection of display parameters
type Displays struct {
	items []*DisplayItem
}

// GetDisplays returns the slice of Display objects in the correct order
func (d *Displays) GetDisplays() []*data.Display {
	displays := make([]*data.Display, len(d.items))
	for i, item := range d.items {
		displays[i] = item.Display
	}
	return displays
}

// GetItems returns the slice of DisplayItem objects with names
func (d *Displays) GetItems() []*DisplayItem {
	return d.items
}

// IsEmpty returns true if no displays are defined
func (d *Displays) IsEmpty() bool {
	return len(d.items) == 0
}

// Count returns the number of displays
func (d *Displays) Count() int {
	return len(d.items)
}

// DisplaysFromRequest extracts and validates display parameters from HTTP request
// Parses query parameter "display[]" which can appear multiple times
// Also supports named parameters: display[name]
// Returns Displays with valid values (empty on error) and any validation errors
func DisplaysFromRequest(r *http.Request) (*Displays, error) {
	return DisplaysFromRequestWithDefaults(r, nil, nil)
}

// DisplaysFromRequestWithDefaults extracts displays with default fallback and optional validation
// If no display parameters provided, uses defaultDisplays
// defaultDisplays can be nil for no default displays
// validator can be nil to skip field validation
// Supports both named and unnamed parameters:
//   - Named: ?display[1]=name&display[2]=email (ordered alphabetically by name)
//   - Unnamed: ?display[]=name&display[]=email (auto-indexed as "000000000", "000000001", etc.)
func DisplaysFromRequestWithDefaults(r *http.Request, defaultDisplays []*data.Display, validator validation.FieldValidator) (*Displays, error) {
	query := r.URL.Query()

	// Collect all display parameters (both named and unnamed)
	displayMap := make(map[string]string)
	unnamedIndex := 0

	// Check for unnamed parameters: display[]
	unnamedParams := query["display[]"]
	for _, directive := range unnamedParams {
		// Auto-generate numeric index with zero-padding for proper alphabetical sorting
		name := fmt.Sprintf("%09d", unnamedIndex)
		displayMap[name] = directive
		unnamedIndex++
	}

	// Check for named parameters: display[name]
	for key, values := range query {
		// Match pattern: display[something]
		if strings.HasPrefix(key, "display[") && strings.HasSuffix(key, "]") && key != "display[]" {
			// Extract the name between brackets
			name := key[8 : len(key)-1]
			if len(values) > 0 {
				displayMap[name] = values[0] // Use first value if multiple
			}
		}
	}

	// If no display parameters, use defaults
	if len(displayMap) == 0 {
		return defaultDisplaysToDisplays(defaultDisplays), nil
	}

	// Sort names alphabetically to ensure consistent ordering
	names := make([]string, 0, len(displayMap))
	for name := range displayMap {
		names = append(names, name)
	}
	sort.Strings(names)

	// Process displays in alphabetical order by name
	items := make([]*DisplayItem, 0, len(names))
	var errors []string

	for i, name := range names {
		directive := displayMap[name]
		displayObj, err := DirectiveToDataDisplay(directive)
		if err != nil {
			// Add context: which display name/index failed
			errors = append(errors, fmt.Sprintf("display[%s] (%q): %s", name, directive, err.Error()))
			continue // Skip invalid displays
		}

		// Validate field if validator is provided
		if validator != nil {
			if err := validator.ValidateDisplayField(displayObj.Field, i); err != nil {
				errors = append(errors, err.Error())
				continue // Skip invalid field
			}
		}

		items = append(items, &DisplayItem{
			Name:    name,
			Display: displayObj,
		})
	}

	// If we have errors, combine them
	var finalError error
	if len(errors) > 0 {
		finalError = fmt.Errorf("invalid display parameters: %s", strings.Join(errors, "; "))
	}

	// If all displays were invalid, return defaults
	if len(items) == 0 && finalError != nil {
		return defaultDisplaysToDisplays(defaultDisplays), finalError
	}

	return &Displays{items: items}, finalError
}

// defaultDisplaysToDisplays converts a slice of data.Display to Displays with auto-generated names
func defaultDisplaysToDisplays(defaultDisplays []*data.Display) *Displays {
	if defaultDisplays == nil {
		return &Displays{items: nil}
	}

	items := make([]*DisplayItem, len(defaultDisplays))
	for i, d := range defaultDisplays {
		items[i] = &DisplayItem{
			Name:    fmt.Sprintf("%09d", i),
			Display: d,
		}
	}
	return &Displays{items: items}
}

// DisplaysFromGinContext is a convenience function for Gin framework
func DisplaysFromGinContext(c *gin.Context) (*Displays, error) {
	return DisplaysFromRequest(c.Request)
}

// DisplaysFromGinContextWithDefaults is a convenience function for Gin framework with defaults and optional validation
func DisplaysFromGinContextWithDefaults(c *gin.Context, defaultDisplays []*data.Display, validator validation.FieldValidator) (*Displays, error) {
	return DisplaysFromRequestWithDefaults(c.Request, defaultDisplays, validator)
}

// DirectiveToDataDisplay converts a display directive string to a data.Display
// Supports both "-" and ":" as separators between field and alias
// Alias is optional
// Examples:
//   - "name" → Display{Field: "name", Alias: ""}
//   - "date_of_birth:dob" → Display{Field: "date_of_birth", Alias: "dob"}
//   - "date_of_birth-dob" → Display{Field: "date_of_birth", Alias: "dob"}
//   - "" → error: "directive cannot be empty"
func DirectiveToDataDisplay(directive string) (*data.Display, error) {
	if directive == "" {
		return nil, fmt.Errorf("directive cannot be empty")
	}

	// Determine which separator is used (prefer colon, fallback to hyphen)
	separator := ""
	if strings.Contains(directive, ":") {
		separator = ":"
	} else if strings.Contains(directive, "-") {
		separator = "-"
	}

	// If no separator, it's just a field name
	if separator == "" {
		return data.NewDisplay(directive), nil
	}

	// Split on separator (limit to 2 parts: field and alias)
	parts := strings.SplitN(directive, separator, 2)

	if len(parts) == 2 {
		field := parts[0]
		alias := parts[1]

		// Validate field is not empty
		if field == "" {
			return nil, fmt.Errorf("field cannot be empty")
		}

		// Alias can be empty (will be treated as no alias)
		return data.NewDisplay(field, alias), nil
	}

	// Should not reach here, but handle gracefully
	return data.NewDisplay(directive), nil
}
