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

// TestConvertParamsToInterface tests the ConvertParamsToInterface utility function
func TestConvertParamsToInterface(t *testing.T) {
	t.Run("converts map[string]string to map[string]interface{}", func(t *testing.T) {
		params := map[string]string{
			"name":       "John",
			"email":      "john@example.com",
			"deleted_at": "NULL",
		}

		result := ConvertParamsToInterface(params)

		// Check that result is not nil
		if result == nil {
			t.Fatal("ConvertParamsToInterface() returned nil")
		}

		// Check that all keys are present
		if len(result) != len(params) {
			t.Errorf("ConvertParamsToInterface() returned map with %d entries, want %d", len(result), len(params))
		}

		// Check that values are correct
		for k, v := range params {
			if result[k] != v {
				t.Errorf("ConvertParamsToInterface()[%q] = %v, want %v", k, result[k], v)
			}
		}
	})

	t.Run("handles empty map", func(t *testing.T) {
		params := map[string]string{}
		result := ConvertParamsToInterface(params)

		if result == nil {
			t.Fatal("ConvertParamsToInterface() returned nil for empty map")
		}

		if len(result) != 0 {
			t.Errorf("ConvertParamsToInterface() returned map with %d entries, want 0", len(result))
		}
	})

	t.Run("handles nil map", func(t *testing.T) {
		var params map[string]string = nil
		result := ConvertParamsToInterface(params)

		if result != nil {
			t.Errorf("ConvertParamsToInterface() returned %v for nil map, want nil", result)
		}
	})

	t.Run("works with sqlx-style named parameters", func(t *testing.T) {
		// Simulate parameters from QueryBuilder
		params := map[string]string{
			"filter_0_value": "active",
			"filter_1_value": "2024-01-01",
			"limit":          "100",
			"offset":         "0",
		}

		result := ConvertParamsToInterface(params)

		// Verify all parameters are converted
		if len(result) != 4 {
			t.Errorf("ConvertParamsToInterface() returned map with %d entries, want 4", len(result))
		}

		// Verify specific values
		if result["filter_0_value"] != "active" {
			t.Errorf("ConvertParamsToInterface()[filter_0_value] = %v, want 'active'", result["filter_0_value"])
		}
		if result["limit"] != "100" {
			t.Errorf("ConvertParamsToInterface()[limit] = %v, want '100'", result["limit"])
		}
	})
}
