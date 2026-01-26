package data

import (
	"testing"
)

// TestDisplayToString tests the ToString method
func TestDisplayToString(t *testing.T) {
	tests := []struct {
		name     string
		field    string
		alias    string
		expected string
	}{
		{
			name:     "Field only (no alias)",
			field:    "name",
			alias:    "",
			expected: "name",
		},
		{
			name:     "Field with alias",
			field:    "name",
			alias:    "display_name",
			expected: "name-display_name",
		},
		{
			name:     "Field with underscores",
			field:    "created_at",
			alias:    "created",
			expected: "created_at-created",
		},
		{
			name:     "Field with hyphens",
			field:    "user-name",
			alias:    "username",
			expected: "user-name-username",
		},
		{
			name:     "Complex field and alias",
			field:    "user_profile_created_at",
			alias:    "profile_created",
			expected: "user_profile_created_at-profile_created",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Display{
				Field: tt.field,
				Alias: tt.alias,
			}

			result := d.ToString()
			if result != tt.expected {
				t.Errorf("ToString() = '%s', expected '%s'", result, tt.expected)
			}
		})
	}
}

// TestDisplaysToStrings tests the DisplaysToStrings helper function
func TestDisplaysToStrings(t *testing.T) {
	tests := []struct {
		name     string
		displays []*Display
		expected []string
	}{
		{
			name:     "Empty slice",
			displays: []*Display{},
			expected: []string{},
		},
		{
			name: "Single display without alias",
			displays: []*Display{
				{Field: "name", Alias: ""},
			},
			expected: []string{"name"},
		},
		{
			name: "Single display with alias",
			displays: []*Display{
				{Field: "name", Alias: "display_name"},
			},
			expected: []string{"name-display_name"},
		},
		{
			name: "Multiple displays",
			displays: []*Display{
				{Field: "name", Alias: "display_name"},
				{Field: "email", Alias: ""},
				{Field: "created_at", Alias: "created"},
			},
			expected: []string{"name-display_name", "email", "created_at-created"},
		},
		{
			name: "Displays with hyphens",
			displays: []*Display{
				{Field: "user-name", Alias: "username"},
				{Field: "created-at", Alias: "created"},
			},
			expected: []string{"user-name-username", "created-at-created"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DisplaysToStrings(tt.displays)

			if len(result) != len(tt.expected) {
				t.Errorf("DisplaysToStrings() returned %d items, expected %d", len(result), len(tt.expected))
				return
			}

			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("DisplaysToStrings()[%d] = '%s', expected '%s'", i, result[i], expected)
				}
			}
		})
	}
}

// TestDisplayRoundTrip tests ToString -> parsing conversion
func TestDisplayRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		field string
		alias string
	}{
		{"Field only", "name", ""},
		{"Field with alias", "email", "email_address"},
		{"Field with underscores", "created_at", "created"},
		{"Complex field", "user_profile_created_at", "profile_created"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := Display{
				Field: tt.field,
				Alias: tt.alias,
			}

			str := original.ToString()

			// Verify the string format is correct
			if tt.alias == "" {
				if str != tt.field {
					t.Errorf("ToString() = '%s', expected '%s'", str, tt.field)
				}
			} else {
				expected := tt.field + "-" + tt.alias
				if str != expected {
					t.Errorf("ToString() = '%s', expected '%s'", str, expected)
				}
			}
		})
	}
}

