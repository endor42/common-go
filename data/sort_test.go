package data

import (
	"testing"
)

// TestNewSort tests the primary constructor with default ASC direction
func TestNewSort(t *testing.T) {
	s, err := NewSort("name")
	if err != nil {
		t.Fatalf("NewSort failed: %v", err)
	}

	if s.Field != "name" {
		t.Errorf("Expected field 'name', got '%s'", s.Field)
	}

	if s.Direction != SortDirectionAsc {
		t.Errorf("Expected direction 'ASC', got '%s'", s.Direction)
	}
}

// TestNewSortAsc tests explicit ASC constructor
func TestNewSortAsc(t *testing.T) {
	s, err := NewSortAsc("email")
	if err != nil {
		t.Fatalf("NewSortAsc failed: %v", err)
	}

	if s.Field != "email" {
		t.Errorf("Expected field 'email', got '%s'", s.Field)
	}

	if s.Direction != SortDirectionAsc {
		t.Errorf("Expected direction 'ASC', got '%s'", s.Direction)
	}
}

// TestNewSortDesc tests DESC constructor
func TestNewSortDesc(t *testing.T) {
	s, err := NewSortDesc("createdAt")
	if err != nil {
		t.Fatalf("NewSortDesc failed: %v", err)
	}

	if s.Field != "createdAt" {
		t.Errorf("Expected field 'createdAt', got '%s'", s.Field)
	}

	if s.Direction != SortDirectionDesc {
		t.Errorf("Expected direction 'DESC', got '%s'", s.Direction)
	}
}

// TestNewSortWithDirection tests full control constructor
func TestNewSortWithDirection(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		direction string
		wantErr   bool
	}{
		{"Valid ASC", "name", SortDirectionAsc, false},
		{"Valid DESC", "price", SortDirectionDesc, false},
		{"Empty field", "", SortDirectionAsc, true},
		{"Invalid direction", "name", "INVALID", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewSortWithDirection(tt.field, tt.direction)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSortWithDirection() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if s.Field != tt.field {
					t.Errorf("Expected field '%s', got '%s'", tt.field, s.Field)
				}
				if s.Direction != tt.direction {
					t.Errorf("Expected direction '%s', got '%s'", tt.direction, s.Direction)
				}
			}
		})
	}
}

// TestSortToString tests the ToString method
func TestSortToString(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		direction string
		expected  string
	}{
		{"ASC sort", "name", SortDirectionAsc, "name-ASC"},
		{"DESC sort", "createdAt", SortDirectionDesc, "createdAt-DESC"},
		{"Field with hyphen", "created-at", SortDirectionDesc, "created-at-DESC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewSortWithDirection(tt.field, tt.direction)
			if err != nil {
				t.Fatalf("NewSortWithDirection failed: %v", err)
			}

			result := s.ToString()
			if result != tt.expected {
				t.Errorf("ToString() = '%s', expected '%s'", result, tt.expected)
			}
		})
	}
}

// TestNewSortFromString tests parsing from string
func TestNewSortFromString(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedField string
		expectedDir   string
		wantErr       bool
	}{
		{"Simple ASC", "name-ASC", "name", SortDirectionAsc, false},
		{"Simple DESC", "createdAt-DESC", "createdAt", SortDirectionDesc, false},
		{"No direction", "age", "age", SortDirectionAsc, false},
		{"Lowercase asc", "name-asc", "name", SortDirectionAsc, false},
		{"Lowercase desc", "price-desc", "price", SortDirectionDesc, false},
		{"Mixed case", "email-DeSc", "email", SortDirectionDesc, false},
		{"Field with hyphen", "created-at-DESC", "created-at", SortDirectionDesc, false},
		{"Field with multiple hyphens", "user-first-name-ASC", "user-first-name", SortDirectionAsc, false},
		{"Field with hyphen no direction", "user-email", "user-email", SortDirectionAsc, false},
		{"Complex field name", "user-profile-created-at-DESC", "user-profile-created-at", SortDirectionDesc, false},
		{"Field ending with desc", "description", "description", SortDirectionAsc, false},
		{"Empty string", "", "", SortDirectionAsc, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewSortFromString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSortFromString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if s.Field != tt.expectedField {
					t.Errorf("Field = '%s', expected '%s'", s.Field, tt.expectedField)
				}
				if s.Direction != tt.expectedDir {
					t.Errorf("Direction = '%s', expected '%s'", s.Direction, tt.expectedDir)
				}
			}
		})
	}
}

// TestSortRoundTrip tests ToString -> FromString conversion
func TestSortRoundTrip(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		direction string
	}{
		{"Simple ASC", "name", SortDirectionAsc},
		{"Simple DESC", "createdAt", SortDirectionDesc},
		{"Field with hyphen", "created-at", SortDirectionDesc},
		{"Complex field", "user-profile-created-at", SortDirectionAsc},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original, err := NewSortWithDirection(tt.field, tt.direction)
			if err != nil {
				t.Fatalf("NewSortWithDirection failed: %v", err)
			}

			str := original.ToString()
			parsed, err := NewSortFromString(str)
			if err != nil {
				t.Fatalf("NewSortFromString failed: %v", err)
			}

			if parsed.Field != original.Field {
				t.Errorf("Round-trip field mismatch: got '%s', expected '%s'", parsed.Field, original.Field)
			}
			if parsed.Direction != original.Direction {
				t.Errorf("Round-trip direction mismatch: got '%s', expected '%s'", parsed.Direction, original.Direction)
			}
		})
	}
}

// TestSortCaseInsensitivity tests that direction is case insensitive
func TestSortCaseInsensitivity(t *testing.T) {
	tests := []struct {
		input1 string
		input2 string
	}{
		{"name-ASC", "name-asc"},
		{"name-ASC", "name-Asc"},
		{"price-DESC", "price-desc"},
		{"price-DESC", "price-DeSc"},
	}

	for _, tt := range tests {
		t.Run(tt.input1+" vs "+tt.input2, func(t *testing.T) {
			s1, err1 := NewSortFromString(tt.input1)
			s2, err2 := NewSortFromString(tt.input2)

			if err1 != nil || err2 != nil {
				t.Fatalf("NewSortFromString failed: err1=%v, err2=%v", err1, err2)
			}

			if s1.Field != s2.Field {
				t.Errorf("Field mismatch: '%s' vs '%s'", s1.Field, s2.Field)
			}
			if s1.Direction != s2.Direction {
				t.Errorf("Direction mismatch: '%s' vs '%s'", s1.Direction, s2.Direction)
			}
		})
	}
}

// TestSortValidation tests the Validate method
func TestSortValidation(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		direction string
		wantErr   bool
	}{
		{"Valid ASC", "name", SortDirectionAsc, false},
		{"Valid DESC", "price", SortDirectionDesc, false},
		{"Empty field", "", SortDirectionAsc, true},
		{"Invalid direction", "name", "INVALID", true},
		{"Empty direction", "name", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Sort{
				Field:     tt.field,
				Direction: tt.direction,
			}

			err := s.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestSortsToStrings tests the SortsToStrings helper function
func TestSortsToStrings(t *testing.T) {
	tests := []struct {
		name     string
		sorts    []*Sort
		expected []string
	}{
		{
			name:     "Empty slice",
			sorts:    []*Sort{},
			expected: []string{},
		},
		{
			name: "Single sort",
			sorts: []*Sort{
				{Field: "name", Direction: SortDirectionAsc},
			},
			expected: []string{"name-ASC"},
		},
		{
			name: "Multiple sorts",
			sorts: []*Sort{
				{Field: "name", Direction: SortDirectionAsc},
				{Field: "createdAt", Direction: SortDirectionDesc},
				{Field: "price", Direction: SortDirectionAsc},
			},
			expected: []string{"name-ASC", "createdAt-DESC", "price-ASC"},
		},
		{
			name: "Sorts with hyphens in field names",
			sorts: []*Sort{
				{Field: "created-at", Direction: SortDirectionDesc},
				{Field: "user-name", Direction: SortDirectionAsc},
			},
			expected: []string{"created-at-DESC", "user-name-ASC"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SortsToStrings(tt.sorts)

			if len(result) != len(tt.expected) {
				t.Errorf("SortsToStrings() returned %d items, expected %d", len(result), len(tt.expected))
				return
			}

			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("SortsToStrings()[%d] = '%s', expected '%s'", i, result[i], expected)
				}
			}
		})
	}
}
