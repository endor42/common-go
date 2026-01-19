package sql

import (
	"testing"

	"github.com/endor42/common-go/data"
)

// TestBuildPlaceholder tests the buildPlaceholder helper function
func TestBuildPlaceholder(t *testing.T) {
	tests := []struct {
		name           string
		filterIndex    int
		criterionIndex int
		key            string
		expectedResult string
	}{
		{
			name:           "first filter, first criterion",
			filterIndex:    0,
			criterionIndex: 0,
			key:            "status",
			expectedResult: "filter_0_criterion_0_status",
		},
		{
			name:           "first filter, second criterion",
			filterIndex:    0,
			criterionIndex: 1,
			key:            "role",
			expectedResult: "filter_0_criterion_1_role",
		},
		{
			name:           "second filter, first criterion",
			filterIndex:    1,
			criterionIndex: 0,
			key:            "price",
			expectedResult: "filter_1_criterion_0_price",
		},
		{
			name:           "multiple digit indices",
			filterIndex:    10,
			criterionIndex: 25,
			key:            "name",
			expectedResult: "filter_10_criterion_25_name",
		},
		{
			name:           "key with underscores",
			filterIndex:    0,
			criterionIndex: 0,
			key:            "user_email",
			expectedResult: "filter_0_criterion_0_user_email",
		},
		{
			name:           "having key",
			filterIndex:    2,
			criterionIndex: 3,
			key:            "having",
			expectedResult: "filter_2_criterion_3_having",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildPlaceholder(tt.filterIndex, tt.criterionIndex, tt.key)
			if result != tt.expectedResult {
				t.Errorf("buildPlaceholder(%d, %d, %q) = %q, want %q",
					tt.filterIndex, tt.criterionIndex, tt.key, result, tt.expectedResult)
			}
		})
	}
}

// TestSplitFilters tests the splitFilters function
func TestSplitFilters(t *testing.T) {
	tests := []struct {
		name                  string
		filters               []*data.Filter
		expectedWhereCount    int
		expectedHavingCount   int
		expectedWhereIndices  []int
		expectedHavingIndices []int
	}{
		{
			name:                  "empty filters",
			filters:               []*data.Filter{},
			expectedWhereCount:    0,
			expectedHavingCount:   0,
			expectedWhereIndices:  []int{},
			expectedHavingIndices: []int{},
		},
		{
			name: "all WHERE filters",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "price", Operator: "lt", Type: "value", Value: "100"},
					},
				},
			},
			expectedWhereCount:    2,
			expectedHavingCount:   0,
			expectedWhereIndices:  []int{0, 1},
			expectedHavingIndices: []int{},
		},
		{
			name: "all HAVING filters",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "having", Operator: "gt", Type: "value", Value: "5"},
					},
				},
				{
					Logic: "OR",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "having", Operator: "lt", Type: "value", Value: "10"},
					},
				},
			},
			expectedWhereCount:    0,
			expectedHavingCount:   2,
			expectedWhereIndices:  []int{},
			expectedHavingIndices: []int{0, 1},
		},
		{
			name: "mixed WHERE and HAVING filters",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "having", Operator: "gt", Type: "value", Value: "5"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "price", Operator: "lt", Type: "value", Value: "100"},
					},
				},
			},
			expectedWhereCount:    2,
			expectedHavingCount:   1,
			expectedWhereIndices:  []int{0, 2},
			expectedHavingIndices: []int{1},
		},
		{
			name: "filter with multiple criteria - one having",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						&data.StringCriterion{Logic: "OR", Key: "having", Operator: "gt", Type: "value", Value: "5"},
					},
				},
			},
			expectedWhereCount:    0,
			expectedHavingCount:   1,
			expectedWhereIndices:  []int{},
			expectedHavingIndices: []int{0},
		},
		{
			name: "nil filter in array",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
				nil,
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "price", Operator: "lt", Type: "value", Value: "100"},
					},
				},
			},
			expectedWhereCount:    2,
			expectedHavingCount:   0,
			expectedWhereIndices:  []int{0, 2},
			expectedHavingIndices: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			whereFilters, havingFilters := splitFilters(tt.filters)

			// Check counts
			if len(whereFilters) != tt.expectedWhereCount {
				t.Errorf("splitFilters() WHERE count = %d, want %d", len(whereFilters), tt.expectedWhereCount)
			}
			if len(havingFilters) != tt.expectedHavingCount {
				t.Errorf("splitFilters() HAVING count = %d, want %d", len(havingFilters), tt.expectedHavingCount)
			}

			// Check WHERE indices
			for i, expected := range tt.expectedWhereIndices {
				if i >= len(whereFilters) {
					t.Errorf("splitFilters() missing WHERE filter at position %d", i)
					continue
				}
				if whereFilters[i].index != expected {
					t.Errorf("splitFilters() WHERE filter[%d].index = %d, want %d", i, whereFilters[i].index, expected)
				}
			}

			// Check HAVING indices
			for i, expected := range tt.expectedHavingIndices {
				if i >= len(havingFilters) {
					t.Errorf("splitFilters() missing HAVING filter at position %d", i)
					continue
				}
				if havingFilters[i].index != expected {
					t.Errorf("splitFilters() HAVING filter[%d].index = %d, want %d", i, havingFilters[i].index, expected)
				}
			}
		})
	}
}

// TestTrimLeadingLogic tests the trimLeadingLogic helper function
func TestTrimLeadingLogic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trim AND",
			input:    "AND `users`.`status` = :status",
			expected: "`users`.`status` = :status",
		},
		{
			name:     "trim OR",
			input:    "OR `users`.`role` = :role",
			expected: "`users`.`role` = :role",
		},
		{
			name:     "no leading logic",
			input:    "`users`.`name` = :name",
			expected: "`users`.`name` = :name",
		},
		{
			name:     "AND in middle",
			input:    "`users`.`status` = :status AND `users`.`role` = :role",
			expected: "`users`.`status` = :status AND `users`.`role` = :role",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "just AND",
			input:    "AND",
			expected: "AND",
		},
		{
			name:     "just OR",
			input:    "OR",
			expected: "OR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := trimLeadingLogic(tt.input)
			if result != tt.expected {
				t.Errorf("trimLeadingLogic(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestBuildFilterClause tests the buildFilterClause function
func TestBuildFilterClause(t *testing.T) {
	tests := []struct {
		name              string
		filter            *data.Filter
		filterIndex       int
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		useCollation      bool
		castType          string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name:              "nil filter returns error",
			filter:            nil,
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name: "empty criteria returns empty clause",
			filter: &data.Filter{
				Logic:    "AND",
				Criteria: []data.Criterion{},
			},
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "single criterion - no parentheses",
			filter: &data.Filter{
				Logic: "AND",
				Criteria: []data.Criterion{
					&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
				},
			},
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR)",
			expectedParams:    map[string]string{"filter_0_criterion_0_status": "active"},
			expectError:       false,
		},
		{
			name: "multiple criteria with AND logic - wrapped in parentheses",
			filter: &data.Filter{
				Logic: "AND",
				Criteria: []data.Criterion{
					&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
				},
			},
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "(CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) AND CAST(`users`.`role` AS CHAR) =  CAST(:filter_0_criterion_1_role AS CHAR))",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_0_criterion_1_role":   "admin",
			},
			expectError: false,
		},
		{
			name: "multiple criteria with OR logic",
			filter: &data.Filter{
				Logic: "AND",
				Criteria: []data.Criterion{
					&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					&data.StringCriterion{Logic: "OR", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
				},
			},
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "(CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) OR CAST(`users`.`role` AS CHAR) =  CAST(:filter_0_criterion_1_role AS CHAR))",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_0_criterion_1_role":   "admin",
			},
			expectError: false,
		},
		{
			name: "filter index 1 - different placeholder prefix",
			filter: &data.Filter{
				Logic: "AND",
				Criteria: []data.Criterion{
					&data.StringCriterion{Logic: "AND", Key: "price", Operator: "gt", Type: "value", Value: "100"},
				},
			},
			filterIndex:       1,
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`products`.`price` AS DECIMAL(65,0)) > CAST(:filter_1_criterion_0_price AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"filter_1_criterion_0_price": "100"},
			expectError:       false,
		},
		{
			name: "nil criterion in array - skipped",
			filter: &data.Filter{
				Logic: "AND",
				Criteria: []data.Criterion{
					&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					nil,
					&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
				},
			},
			filterIndex:       0,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "(CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) AND CAST(`users`.`role` AS CHAR) =  CAST(:filter_0_criterion_2_role AS CHAR))",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_0_criterion_2_role":   "admin",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := buildFilterClause(tt.filter, tt.filterIndex, tt.fieldMap, tt.defaultTable, tt.flavor, tt.useCollation, tt.castType)

			if tt.expectError {
				if err == nil {
					t.Errorf("buildFilterClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("buildFilterClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("buildFilterClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("buildFilterClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("buildFilterClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("buildFilterClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestCombineFilterClauses tests the combineFilterClauses function
func TestCombineFilterClauses(t *testing.T) {
	tests := []struct {
		name              string
		filters           []filterCategory
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		useCollation      bool
		castType          string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name:              "empty filters",
			filters:           []filterCategory{},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "single filter",
			filters: []filterCategory{
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						},
					},
					index: 0,
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR)",
			expectedParams:    map[string]string{"filter_0_criterion_0_status": "active"},
			expectError:       false,
		},
		{
			name: "two filters with AND logic",
			filters: []filterCategory{
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						},
					},
					index: 0,
				},
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
						},
					},
					index: 1,
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) AND CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_0_role AS CHAR)",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_1_criterion_0_role":   "admin",
			},
			expectError: false,
		},
		{
			name: "two filters with OR logic",
			filters: []filterCategory{
				{
					filter: &data.Filter{
						Logic: "OR",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						},
					},
					index: 0,
				},
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
						},
					},
					index: 1,
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) OR CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_0_role AS CHAR)",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_1_criterion_0_role":   "admin",
			},
			expectError: false,
		},
		{
			name: "three filters with mixed logic",
			filters: []filterCategory{
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						},
					},
					index: 0,
				},
				{
					filter: &data.Filter{
						Logic: "OR",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
						},
					},
					index: 1,
				},
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "verified", Operator: "eq", Type: "value", Value: "true"},
						},
					},
					index: 2,
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) AND CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_0_role AS CHAR) OR CAST(`users`.`verified` AS CHAR) =  CAST(:filter_2_criterion_0_verified AS CHAR)",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status":   "active",
				"filter_1_criterion_0_role":     "admin",
				"filter_2_criterion_0_verified": "true",
			},
			expectError: false,
		},
		{
			name: "filters with multiple criteria each",
			filters: []filterCategory{
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
							&data.StringCriterion{Logic: "OR", Key: "status", Operator: "eq", Type: "value", Value: "pending"},
						},
					},
					index: 0,
				},
				{
					filter: &data.Filter{
						Logic: "AND",
						Criteria: []data.Criterion{
							&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
							&data.StringCriterion{Logic: "OR", Key: "role", Operator: "eq", Type: "value", Value: "moderator"},
						},
					},
					index: 1,
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "(CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) OR CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_1_status AS CHAR)) AND (CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_0_role AS CHAR) OR CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_1_role AS CHAR))",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_0_criterion_1_status": "pending",
				"filter_1_criterion_0_role":   "admin",
				"filter_1_criterion_1_role":   "moderator",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := combineFilterClauses(tt.filters, tt.fieldMap, tt.defaultTable, tt.flavor, tt.useCollation, tt.castType)

			if tt.expectError {
				if err == nil {
					t.Errorf("combineFilterClauses() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("combineFilterClauses() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("combineFilterClauses() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("combineFilterClauses() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("combineFilterClauses() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("combineFilterClauses() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestBuildFilterSql tests the main BuildFilterSql function
func TestBuildFilterSql(t *testing.T) {
	tests := []struct {
		name              string
		filters           []*data.Filter
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		useCollation      bool
		castType          string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name:              "empty filters",
			filters:           []*data.Filter{},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "single WHERE filter",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "WHERE CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR)",
			expectedParams:    map[string]string{"filter_0_criterion_0_status": "active"},
			expectError:       false,
		},
		{
			name: "single HAVING filter",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "having", Operator: "gt", Type: "value", Value: "5"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "HAVING CAST(`users`.`having` AS DECIMAL(65,0)) > CAST(:filter_0_criterion_0_having AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"filter_0_criterion_0_having": "5"},
			expectError:       false,
		},
		{
			name: "multiple WHERE filters",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "WHERE CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) AND CAST(`users`.`role` AS CHAR) =  CAST(:filter_1_criterion_0_role AS CHAR)",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_1_criterion_0_role":   "admin",
			},
			expectError: false,
		},
		{
			name: "WHERE and HAVING filters combined",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
						&data.StringCriterion{Logic: "OR", Key: "role", Operator: "eq", Type: "value", Value: "admin"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "having", Operator: "gt", Type: "value", Value: "5"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "price", Operator: "lt", Type: "value", Value: "100"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "WHERE (CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) OR CAST(`users`.`role` AS CHAR) =  CAST(:filter_0_criterion_1_role AS CHAR)) AND CAST(`users`.`price` AS DECIMAL(65,0)) < CAST(:filter_2_criterion_0_price AS DECIMAL(65,0)) HAVING CAST(`users`.`having` AS DECIMAL(65,0)) > CAST(:filter_1_criterion_0_having AS DECIMAL(65,0))",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status": "active",
				"filter_0_criterion_1_role":   "admin",
				"filter_1_criterion_0_having": "5",
				"filter_2_criterion_0_price":  "100",
			},
			expectError: false,
		},
		{
			name: "complex filter with OR logic between filters",
			filters: []*data.Filter{
				{
					Logic: "OR",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "status", Operator: "eq", Type: "value", Value: "active"},
					},
				},
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "verified", Operator: "eq", Type: "value", Value: "true"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "WHERE CAST(`users`.`status` AS CHAR) =  CAST(:filter_0_criterion_0_status AS CHAR) OR CAST(`users`.`verified` AS CHAR) =  CAST(:filter_1_criterion_0_verified AS CHAR)",
			expectedParams: map[string]string{
				"filter_0_criterion_0_status":   "active",
				"filter_1_criterion_0_verified": "true",
			},
			expectError: false,
		},
		{
			name: "filter with field mapping",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "user_email", Operator: "inc", Type: "value", Value: "test"},
					},
				},
			},
			fieldMap:          map[string]string{"user_email": "accounts"},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			useCollation:      false,
			castType:          "",
			expectedStatement: "WHERE CAST(`accounts`.`user_email` AS CHAR) LIKE  CONCAT('%', CAST(:filter_0_criterion_0_user_email AS CHAR), '%')",
			expectedParams:    map[string]string{"filter_0_criterion_0_user_email": "test"},
			expectError:       false,
		},
		{
			name: "postgres flavor",
			filters: []*data.Filter{
				{
					Logic: "AND",
					Criteria: []data.Criterion{
						&data.StringCriterion{Logic: "AND", Key: "username", Operator: "eq", Type: "value", Value: "admin"},
					},
				},
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorPostgres,
			useCollation:      false,
			castType:          "",
			expectedStatement: `WHERE CAST("users"."username" AS CHAR) =  CAST(:filter_0_criterion_0_username AS CHAR)`,
			expectedParams:    map[string]string{"filter_0_criterion_0_username": "admin"},
			expectError:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := BuildFilterSql(tt.filters, tt.fieldMap, tt.defaultTable, tt.flavor, tt.useCollation, tt.castType, nil)

			if tt.expectError {
				if err == nil {
					t.Errorf("BuildFilterSql() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("BuildFilterSql() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("BuildFilterSql() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("BuildFilterSql() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("BuildFilterSql() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("BuildFilterSql() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}
