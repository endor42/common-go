package sql

import "testing"

// TestGetSafeFieldNameUtility tests the GetSafeFieldName utility function
func TestGetSafeFieldNameUtility(t *testing.T) {
	tests := []struct {
		name         string
		field        string
		fieldMap     map[string]string
		defaultTable string
		flavor       string
		expected     string
	}{
		{
			name:         "simple field with default table",
			field:        "name",
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "`users`.`name`",
		},
		{
			name:         "field with mapped table",
			field:        "candidate.email",
			fieldMap:     map[string]string{"candidate.email": "candidates"},
			defaultTable: "assessments",
			flavor:       FlavorMysql,
			expected:     "`candidates`.`email`",
		},
		{
			name:         "field with postgres flavor",
			field:        "name",
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorPostgres,
			expected:     `"users"."name"`,
		},
		{
			name:         "field with having keyword in fieldMap",
			field:        "count",
			fieldMap:     map[string]string{"count": "having"},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "`users`.`count`",
		},
		{
			name:         "qualified field name",
			field:        "user.name",
			fieldMap:     map[string]string{},
			defaultTable: "orders",
			flavor:       FlavorMysql,
			expected:     "`orders`.`name`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetSafeFieldName(tt.field, tt.fieldMap, tt.defaultTable, tt.flavor)
			if result != tt.expected {
				t.Errorf("GetSafeFieldName() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestTabledFieldNameUtility tests the TabledFieldName utility function
func TestTabledFieldNameUtility(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		tableName string
		flavor    string
		expected  string
	}{
		{
			name:      "mysql simple field",
			field:     "id",
			tableName: "users",
			flavor:    FlavorMysql,
			expected:  "`users`.`id`",
		},
		{
			name:      "postgres simple field",
			field:     "email",
			tableName: "candidates",
			flavor:    FlavorPostgres,
			expected:  `"candidates"."email"`,
		},
		{
			name:      "bigquery simple field",
			field:     "name",
			tableName: "users",
			flavor:    FlavorBigQuery,
			expected:  "`users`.`name`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TabledFieldName(tt.field, tt.tableName, tt.flavor)
			if result != tt.expected {
				t.Errorf("TabledFieldName() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestEscapeUtility tests the Escape utility function
func TestEscapeUtility(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple string",
			input:    "users",
			expected: "users",
		},
		{
			name:     "string with backslash",
			input:    "test\\value",
			expected: "test\\\\value",
		},
		{
			name:     "string with newline",
			input:    "test\nvalue",
			expected: "test\\nvalue",
		},
		{
			name:     "string with single quote",
			input:    "O'Brien",
			expected: "O\\'Brien",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Escape(tt.input)
			if result != tt.expected {
				t.Errorf("Escape() = %q, want %q", result, tt.expected)
			}
		})
	}
}

