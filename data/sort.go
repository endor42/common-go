package data

import (
	"fmt"
	"strings"
)

const (
	SortDirectionAsc  = "ASC"  // Ascending order (A-Z, 0-9, oldest-newest)
	SortDirectionDesc = "DESC" // Descending order (Z-A, 9-0, newest-oldest)
)

// Validation map for sort directions
var validSortDirections = map[string]bool{
	SortDirectionAsc:  true,
	SortDirectionDesc: true,
}

// Sort represents a sorting specification for ordering data.
//
// # String Format
//
// Sorts use a hyphen-separated format: {field}-{direction}
//
// Examples:
//   - "name-ASC" - sort by name ascending (A to Z)
//   - "price-DESC" - sort by price descending (highest to lowest)
//   - "createdAt-DESC" - sort by creation date descending (newest first)
//
// # Creating Sorts
//
// Most common (ascending order):
//
//	s, _ := data.NewSort("name")           // Sort by name A-Z
//	s, _ := data.NewSort("price")          // Sort by price lowest to highest
//
// Descending order:
//
//	s, _ := data.NewSortDesc("price")      // Sort by price highest to lowest
//	s, _ := data.NewSortDesc("createdAt")  // Sort by date newest first
//
// # Parsing from String
//
// Parse sort strings (case-insensitive direction):
//
//	s, _ := data.NewSortFromString("name-ASC")
//	s, _ := data.NewSortFromString("name-asc")     // Same as above
//	s, _ := data.NewSortFromString("price-DESC")
//	s, _ := data.NewSortFromString("name")         // Defaults to ASC
//
// # Real-World Examples
//
// E-commerce product listing:
//
//	// Show cheapest products first
//	sort, _ := data.NewSort("price")
//
//	// Show most expensive products first
//	sort, _ := data.NewSortDesc("price")
//
//	// Show newest products first
//	sort, _ := data.NewSortDesc("createdAt")
//
// User listing:
//
//	// Sort users alphabetically by name
//	sort, _ := data.NewSort("name")
//
//	// Sort users by registration date (newest first)
//	sort, _ := data.NewSortDesc("registeredAt")
type Sort struct {
	Field     string // Field name to sort by (e.g., "name", "price", "createdAt")
	Direction string // Sort direction: "ASC" or "DESC"
}

// NewSort creates a new Sort with ASC direction (default)
// This is the primary constructor for the most common use case
// Example: NewSort("name") -> Sort{Field: "name", Direction: "ASC"}
func NewSort(field string) (*Sort, error) {
	return NewSortWithDirection(field, SortDirectionAsc)
}

// NewSortAsc creates a new Sort with ASC direction (explicit)
// Example: NewSortAsc("name") -> Sort{Field: "name", Direction: "ASC"}
func NewSortAsc(field string) (*Sort, error) {
	return NewSortWithDirection(field, SortDirectionAsc)
}

// NewSortDesc creates a new Sort with DESC direction
// Example: NewSortDesc("createdAt") -> Sort{Field: "createdAt", Direction: "DESC"}
func NewSortDesc(field string) (*Sort, error) {
	return NewSortWithDirection(field, SortDirectionDesc)
}

// NewSortWithDirection creates a new Sort with the specified direction
// This provides full control over the direction
func NewSortWithDirection(field, direction string) (*Sort, error) {
	s := &Sort{
		Field:     field,
		Direction: direction,
	}

	if err := s.Validate(); err != nil {
		return nil, err
	}

	return s, nil
}

// NewSortFromString parses a sort string and creates a Sort
// Expected format: {field}-{direction} or just {field} (defaults to ASC)
// Direction is case insensitive: "name-asc" and "name-ASC" are equivalent
// Examples: "name-ASC", "createdAt-DESC", "age" (defaults to ASC)
func NewSortFromString(sortStr string) (*Sort, error) {
	parts := strings.Split(sortStr, "-")

	field := parts[0]
	direction := SortDirectionAsc // Default to ASC

	if len(parts) > 1 {
		// Join remaining parts in case field name contains hyphens
		// Last part is direction, everything else is field name
		direction = strings.ToUpper(parts[len(parts)-1])

		// Check if last part is a valid direction (case insensitive)
		if IsValidSortDirection(direction) {
			// If valid, field is everything except last part
			if len(parts) > 2 {
				field = strings.Join(parts[:len(parts)-1], "-")
			}
		} else {
			// If not valid direction, treat entire string as field name
			field = sortStr
			direction = SortDirectionAsc
		}
	}

	return NewSortWithDirection(field, direction)
}

// Validate checks if the sort is valid
func (s Sort) Validate() error {
	if s.Field == "" {
		return fmt.Errorf("sort field cannot be empty")
	}

	if !IsValidSortDirection(s.Direction) {
		return fmt.Errorf("invalid sort direction: %s (must be ASC or DESC)", s.Direction)
	}

	return nil
}

// ToString returns the string representation of the sort
// Format: {field}-{direction}
// Example: "name-ASC" or "createdAt-DESC"
func (s Sort) ToString() string {
	return s.Field + "-" + s.Direction
}

// IsValidSortDirection checks if the given direction is valid
func IsValidSortDirection(direction string) bool {
	return validSortDirections[direction]
}

// GetAvailableSortDirections returns a list of all available sort directions
func GetAvailableSortDirections() []string {
	return []string{
		SortDirectionAsc,
		SortDirectionDesc,
	}
}

func SortsToStrings(sorts []*Sort) []string {
	result := make([]string, len(sorts))
	for i, sort := range sorts {
		result[i] = sort.ToString()
	}
	return result
}
