package sql

import (
	"strings"
	"testing"

	"github.com/endor42/common-go/data"
)

// TestCriterionToBooleanClause tests the CriterionToBooleanClause function
func TestCriterionToBooleanClause(t *testing.T) {
	tests := []struct {
		name         string
		criterion    *data.StringCriterion
		fieldMap     map[string]string
		defaultTable string
		flavor       string
		expected     string
		wantErr      bool
	}{
		{
			name: "bool operator with true value",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "name",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "true",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "AND `users`.`name` IS NOT NULL AND `users`.`name` IS NOT FALSE",
			wantErr:      false,
		},
		{
			name: "bool operator with numeric true (1)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "active",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "1",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "AND `users`.`active` IS NOT NULL AND `users`.`active` IS NOT FALSE",
			wantErr:      false,
		},
		{
			name: "bool operator with false value",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "deleted",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "false",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "AND (`users`.`deleted` IS NULL OR `users`.`deleted` IS FALSE)",
			wantErr:      false,
		},
		{
			name: "bool operator with numeric false (0)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "verified",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "0",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "AND (`users`.`verified` IS NULL OR `users`.`verified` IS FALSE)",
			wantErr:      false,
		},
		{
			name: "bool operator with OR logic and true",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicUnion,
				Key:      "premium",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "true",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "OR `users`.`premium` IS NOT NULL AND `users`.`premium` IS NOT FALSE",
			wantErr:      false,
		},
		{
			name: "bool operator with field mapping",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "candidate.verified",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "true",
			},
			fieldMap:     map[string]string{"candidate.verified": "candidates"},
			defaultTable: "assessments",
			flavor:       FlavorMysql,
			expected:     "AND `candidates`.`verified` IS NOT NULL AND `candidates`.`verified` IS NOT FALSE",
			wantErr:      false,
		},
		{
			name: "bool operator with postgres flavor",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "active",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "true",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorPostgres,
			expected:     `AND "users"."active" IS NOT NULL AND "users"."active" IS NOT FALSE`,
			wantErr:      false,
		},
		{
			name: "bool operator with uppercase TRUE",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "enabled",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "TRUE",
			},
			fieldMap:     map[string]string{},
			defaultTable: "features",
			flavor:       FlavorMysql,
			expected:     "AND `features`.`enabled` IS NOT NULL AND `features`.`enabled` IS NOT FALSE",
			wantErr:      false,
		},
		{
			name:         "nil criterion returns error",
			criterion:    nil,
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			expected:     "",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToBooleanClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CriterionToBooleanClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("CriterionToBooleanClause() unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("CriterionToBooleanClause() returned nil result")
			}

			sql := result.GetSql()
			if sql != tt.expected {
				t.Errorf("CriterionToBooleanClause() = %q, want %q", sql, tt.expected)
			}
		})
	}
}

// TestIsTruthyValue tests the isTruthyValue helper function
func TestIsTruthyValue(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected bool
	}{
		{"lowercase true", "true", true},
		{"uppercase TRUE", "TRUE", true},
		{"mixed case True", "True", true},
		{"numeric 1", "1", true},
		{"lowercase false", "false", false},
		{"uppercase FALSE", "FALSE", false},
		{"mixed case False", "False", false},
		{"numeric 0", "0", false},
		{"empty string", "", false},
		{"random string", "yes", false},
		{"numeric 2", "2", false},
		{"true with spaces", "  true  ", true},
		{"1 with spaces", "  1  ", true},
		{"false with spaces", "  false  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isTruthyValue(tt.value)
			if result != tt.expected {
				t.Errorf("isTruthyValue(%q) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

// TestBuildBooleanClause tests the buildBooleanClause helper function
func TestBuildBooleanClause(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		value     string
		logic     string
		expected  string
	}{
		{
			name:      "AND logic with true",
			fieldName: "`users`.`active`",
			value:     "true",
			logic:     "AND",
			expected:  "AND `users`.`active` IS NOT NULL AND `users`.`active` IS NOT FALSE",
		},
		{
			name:      "AND logic with false",
			fieldName: "`users`.`deleted`",
			value:     "false",
			logic:     "AND",
			expected:  "AND (`users`.`deleted` IS NULL OR `users`.`deleted` IS FALSE)",
		},
		{
			name:      "OR logic with true",
			fieldName: "`users`.`premium`",
			value:     "1",
			logic:     "OR",
			expected:  "OR `users`.`premium` IS NOT NULL AND `users`.`premium` IS NOT FALSE",
		},
		{
			name:      "OR logic with false",
			fieldName: "`users`.`verified`",
			value:     "0",
			logic:     "OR",
			expected:  "OR (`users`.`verified` IS NULL OR `users`.`verified` IS FALSE)",
		},
		{
			name:      "postgres field with true",
			fieldName: `"users"."active"`,
			value:     "true",
			logic:     "AND",
			expected:  `AND "users"."active" IS NOT NULL AND "users"."active" IS NOT FALSE`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := buildBooleanClause(tt.fieldName, tt.value, tt.logic)
			if err != nil {
				t.Fatalf("buildBooleanClause() unexpected error: %v", err)
			}

			sql := result.GetSql()
			if sql != tt.expected {
				t.Errorf("buildBooleanClause() = %q, want %q", sql, tt.expected)
			}
		})
	}
}

// TestCriterionToDirectClause tests the CriterionToDirectClause function
func TestCriterionToDirectClause(t *testing.T) {
	tests := []struct {
		name          string
		criterion     *data.StringCriterion
		fieldMap      map[string]string
		defaultTable  string
		flavor        string
		placeholder   string
		useCollation  bool
		expected      string
		expectedParam map[string]string
		wantErr       bool
		errContains   string
	}{
		{
			name: "eq operator with string value and collation",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "John",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "value",
			useCollation:  true,
			expected:      "AND `users`.`name` =  CAST(John AS CHAR) COLLATE utf8mb4_0900_as_cs",
			expectedParam: map[string]string{"value": "John"},
			wantErr:       false,
		},
		{
			name: "eq operator with numeric value and collation",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "age",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "25",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "age_val",
			useCollation:  true,
			expected:      "AND `users`.`age` =  CAST(25 AS DECIMAL(65,0)) COLLATE utf8mb4_0900_as_cs",
			expectedParam: map[string]string{"age_val": "25"},
			wantErr:       false,
		},
		{
			name: "ne operator with string value without collation (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "status",
				Operator: data.CriterionOpNe,
				Type:     data.CriterionTypeValue,
				Value:    "deleted",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "status_val",
			useCollation:  false,
			expected:      "AND CAST(`users`.`status` AS CHAR) !=  CAST(deleted AS CHAR)",
			expectedParam: map[string]string{"status_val": "deleted"},
			wantErr:       false,
		},
		{
			name: "eqi operator with string value and collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "email",
				Operator: data.CriterionOpEqi,
				Type:     data.CriterionTypeValue,
				Value:    "john@example.com",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "email_val",
			useCollation:  true,
			expected:      "AND `users`.`email` =  CAST(john@example.com AS CHAR) COLLATE utf8mb4_0900_ai_ci",
			expectedParam: map[string]string{"email_val": "john@example.com"},
			wantErr:       false,
		},
		{
			name: "eqi operator with string value without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "email",
				Operator: data.CriterionOpEqi,
				Type:     data.CriterionTypeValue,
				Value:    "JOHN@EXAMPLE.COM",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "email_val",
			useCollation:  false,
			expected:      "AND LOWER(CAST(`users`.`email` AS CHAR )) =  LOWER(CAST(JOHN@EXAMPLE.COM AS CHAR))",
			expectedParam: map[string]string{"email_val": "JOHN@EXAMPLE.COM"},
			wantErr:       false,
		},
		{
			name: "nei operator with string value without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "role",
				Operator: data.CriterionOpNei,
				Type:     data.CriterionTypeValue,
				Value:    "admin",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "role_val",
			useCollation:  false,
			expected:      "AND LOWER(CAST(`users`.`role` AS CHAR )) !=  LOWER(CAST(admin AS CHAR))",
			expectedParam: map[string]string{"role_val": "admin"},
			wantErr:       false,
		},
		{
			name: "eq operator with OR logic",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicUnion,
				Key:      "type",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "premium",
			},
			fieldMap:      map[string]string{},
			defaultTable:  "users",
			flavor:        FlavorMysql,
			placeholder:   "type_val",
			useCollation:  true,
			expected:      "OR `users`.`type` =  CAST(premium AS CHAR) COLLATE utf8mb4_0900_as_cs",
			expectedParam: map[string]string{"type_val": "premium"},
			wantErr:       false,
		},
		{
			name: "eq operator with field mapping",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "candidate.email",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "test@example.com",
			},
			fieldMap:      map[string]string{"candidate.email": "candidates"},
			defaultTable:  "assessments",
			flavor:        FlavorMysql,
			placeholder:   "email",
			useCollation:  true,
			expected:      "AND `candidates`.`email` =  CAST(test@example.com AS CHAR) COLLATE utf8mb4_0900_as_cs",
			expectedParam: map[string]string{"email": "test@example.com"},
			wantErr:       false,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    data.CriterionLogicIntersection,
				Key:      "age",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeValue,
				Value:    "18",
			},
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			placeholder:  "age_val",
			useCollation: true,
			wantErr:      true,
			errContains:  "unsupported operator for direct clause",
		},
		{
			name:         "nil criterion",
			criterion:    nil,
			fieldMap:     map[string]string{},
			defaultTable: "users",
			flavor:       FlavorMysql,
			placeholder:  "val",
			useCollation: true,
			wantErr:      true,
			errContains:  "criterion cannot be nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToDirectClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder, tt.useCollation)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CriterionToDirectClause() expected error but got none")
					return
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("CriterionToDirectClause() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("CriterionToDirectClause() unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("CriterionToDirectClause() returned nil result")
			}

			sql := result.GetSql()
			if sql != tt.expected {
				t.Errorf("CriterionToDirectClause() SQL = %q, want %q", sql, tt.expected)
			}

			// Check parameters
			if tt.expectedParam != nil {
				for key, expectedVal := range tt.expectedParam {
					if actualVal, ok := result.Parameters[key]; !ok {
						t.Errorf("CriterionToDirectClause() missing parameter %q", key)
					} else if actualVal != expectedVal {
						t.Errorf("CriterionToDirectClause() parameter %q = %q, want %q", key, actualVal, expectedVal)
					}
				}
			}
		})
	}
}

// TestBuildDirectClause tests the buildDirectClause helper function
func TestBuildDirectClause(t *testing.T) {
	tests := []struct {
		name          string
		fieldName     string
		comparand     string
		op            string
		castType      string
		collate       string
		logic         string
		useCollation  bool
		caseSensitive bool
		expected      string
	}{
		{
			name:          "with collation - string type",
			fieldName:     "`users`.`name`",
			comparand:     ":value",
			op:            "=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_as_cs",
			logic:         "AND",
			useCollation:  true,
			caseSensitive: true,
			expected:      "AND `users`.`name` =  CAST(:value AS CHAR) COLLATE utf8mb4_0900_as_cs",
		},
		{
			name:          "with collation - numeric type",
			fieldName:     "`users`.`age`",
			comparand:     ":age_val",
			op:            "=",
			castType:      DecimalCast,
			collate:       "utf8mb4_0900_as_cs",
			logic:         "AND",
			useCollation:  true,
			caseSensitive: true,
			expected:      "AND `users`.`age` =  CAST(:age_val AS DECIMAL(65,0)) COLLATE utf8mb4_0900_as_cs",
		},
		{
			name:          "without collation - case sensitive - string",
			fieldName:     "`users`.`status`",
			comparand:     ":status_val",
			op:            "!=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_as_cs",
			logic:         "AND",
			useCollation:  false,
			caseSensitive: true,
			expected:      "AND CAST(`users`.`status` AS CHAR) !=  CAST(:status_val AS CHAR)",
		},
		{
			name:          "without collation - case insensitive - string",
			fieldName:     "`users`.`email`",
			comparand:     ":email_val",
			op:            "=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_ai_ci",
			logic:         "AND",
			useCollation:  false,
			caseSensitive: false,
			expected:      "AND LOWER(CAST(`users`.`email` AS CHAR )) =  LOWER(CAST(:email_val AS CHAR))",
		},
		{
			name:          "without collation - case insensitive - numeric",
			fieldName:     "`users`.`age`",
			comparand:     ":age_val",
			op:            "=",
			castType:      DecimalCast,
			collate:       "utf8mb4_0900_ai_ci",
			logic:         "AND",
			useCollation:  false,
			caseSensitive: false,
			expected:      "AND CAST(`users`.`age` AS DECIMAL(65,0)) =  CAST(:age_val AS DECIMAL(65,0))",
		},
		{
			name:          "OR logic with collation",
			fieldName:     "`users`.`type`",
			comparand:     ":type_val",
			op:            "=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_as_cs",
			logic:         "OR",
			useCollation:  true,
			caseSensitive: true,
			expected:      "OR `users`.`type` =  CAST(:type_val AS CHAR) COLLATE utf8mb4_0900_as_cs",
		},
		{
			name:          "not equals with case insensitive",
			fieldName:     "`users`.`role`",
			comparand:     ":role_val",
			op:            "!=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_ai_ci",
			logic:         "AND",
			useCollation:  false,
			caseSensitive: false,
			expected:      "AND LOWER(CAST(`users`.`role` AS CHAR )) !=  LOWER(CAST(:role_val AS CHAR))",
		},
		{
			name:          "postgres field names",
			fieldName:     `"users"."name"`,
			comparand:     ":name_val",
			op:            "=",
			castType:      StringCast,
			collate:       "utf8mb4_0900_as_cs",
			logic:         "AND",
			useCollation:  true,
			caseSensitive: true,
			expected:      `AND "users"."name" =  CAST(:name_val AS CHAR) COLLATE utf8mb4_0900_as_cs`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildDirectClause(tt.fieldName, tt.comparand, tt.op, tt.castType, tt.collate, tt.logic, tt.useCollation, tt.caseSensitive)
			if result != tt.expected {
				t.Errorf("buildDirectClause() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestDetectValueType tests the detectValueType helper function
func TestDetectValueType(t *testing.T) {
	tests := []struct {
		name          string
		value         string
		flavor        string
		expectedMySQL string
		expectedPG    string
	}{
		// Numeric values (same for all flavors)
		{name: "integer", value: "123", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "negative integer", value: "-456", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "decimal", value: "123.45", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "negative decimal", value: "-123.45", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "zero", value: "0", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "scientific notation", value: "1.23e10", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},

		// DateTime values (same for all flavors)
		{name: "datetime", value: "2024-01-15 14:30:00", flavor: FlavorMysql, expectedMySQL: DateTimeCast, expectedPG: DateTimeCast},
		{name: "datetime with microseconds", value: "2024-01-15 14:30:00.123456", flavor: FlavorMysql, expectedMySQL: DateTimeCast, expectedPG: DateTimeCast},
		{name: "datetime with single digit microseconds", value: "2024-01-15 14:30:00.1", flavor: FlavorMysql, expectedMySQL: DateTimeCast, expectedPG: DateTimeCast},
		{name: "datetime midnight", value: "2024-01-15 00:00:00", flavor: FlavorMysql, expectedMySQL: DateTimeCast, expectedPG: DateTimeCast},

		// Date values (same for all flavors)
		{name: "date", value: "2024-01-15", flavor: FlavorMysql, expectedMySQL: DateCast, expectedPG: DateCast},
		{name: "date first of year", value: "2024-01-01", flavor: FlavorMysql, expectedMySQL: DateCast, expectedPG: DateCast},
		{name: "date end of year", value: "2024-12-31", flavor: FlavorMysql, expectedMySQL: DateCast, expectedPG: DateCast},

		// Time values (same for all flavors)
		{name: "time", value: "14:30:00", flavor: FlavorMysql, expectedMySQL: TimeCast, expectedPG: TimeCast},
		{name: "time with microseconds", value: "14:30:00.123456", flavor: FlavorMysql, expectedMySQL: TimeCast, expectedPG: TimeCast},
		{name: "time midnight", value: "00:00:00", flavor: FlavorMysql, expectedMySQL: TimeCast, expectedPG: TimeCast},
		{name: "time end of day", value: "23:59:59", flavor: FlavorMysql, expectedMySQL: TimeCast, expectedPG: TimeCast},

		// String values (flavor-dependent)
		{name: "simple string", value: "hello", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
		{name: "string with spaces", value: "hello world", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
		{name: "empty string", value: "", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
		{name: "string with numbers", value: "abc123", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
		{name: "invalid date", value: "2024-13-01", flavor: FlavorMysql, expectedMySQL: DateCast, expectedPG: DateCast}, // Regex matches format, DB will validate
		{name: "partial date", value: "2024-01", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
		{name: "date with slashes", value: "2024/01/15", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},

		// Edge cases
		{name: "whitespace around number", value: "  123  ", flavor: FlavorMysql, expectedMySQL: DecimalCast, expectedPG: DecimalCast},
		{name: "whitespace around datetime", value: "  2024-01-15 14:30:00  ", flavor: FlavorMysql, expectedMySQL: DateTimeCast, expectedPG: DateTimeCast},
		{name: "just whitespace", value: "   ", flavor: FlavorMysql, expectedMySQL: "CHAR", expectedPG: "TEXT"},
	}

	for _, tt := range tests {
		// Test MySQL flavor
		t.Run(tt.name+" (MySQL)", func(t *testing.T) {
			result := detectValueType(tt.value, FlavorMysql)
			if result != tt.expectedMySQL {
				t.Errorf("detectValueType(%q, FlavorMysql) = %q, want %q", tt.value, result, tt.expectedMySQL)
			}
		})

		// Test PostgreSQL flavor
		t.Run(tt.name+" (PostgreSQL)", func(t *testing.T) {
			result := detectValueType(tt.value, FlavorPostgres)
			if result != tt.expectedPG {
				t.Errorf("detectValueType(%q, FlavorPostgres) = %q, want %q", tt.value, result, tt.expectedPG)
			}
		})
	}
}

// TestCriterionToContainsClause tests the CriterionToContainsClause function
func TestCriterionToContainsClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         *data.StringCriterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		useCollation      bool
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "inc operator with collation",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "John",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`name` LIKE  CONCAT('%', CAST(:name_val AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"name_val": "John"},
			expectError:       false,
		},
		{
			name: "inci operator with collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "description",
				Operator: data.CriterionOpInci,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "desc_val",
			useCollation:      true,
			expectedStatement: "AND `products`.`description` LIKE  CONCAT('%', CAST(:desc_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"desc_val": "test"},
			expectError:       false,
		},
		{
			name: "ninc operator with collation (not contains)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpNinc,
				Type:     data.CriterionTypeValue,
				Value:    "spam",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`email` NOT LIKE  CONCAT('%', CAST(:email_val AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"email_val": "spam"},
			expectError:       false,
		},
		{
			name: "ninci operator with collation (not contains, case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "comment",
				Operator: data.CriterionOpNinci,
				Type:     data.CriterionTypeValue,
				Value:    "bad",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "reviews",
			flavor:            FlavorMysql,
			placeholder:       "comment_val",
			useCollation:      true,
			expectedStatement: "OR `reviews`.`comment` NOT LIKE  CONCAT('%', CAST(:comment_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"comment_val": "bad"},
			expectError:       false,
		},
		{
			name: "inc operator without collation (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "title",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "Manager",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "jobs",
			flavor:            FlavorMysql,
			placeholder:       "title_val",
			useCollation:      false,
			expectedStatement: "AND CAST(`jobs`.`title` AS CHAR) LIKE  CONCAT('%', CAST(:title_val AS CHAR), '%')",
			expectedParams:    map[string]string{"title_val": "Manager"},
			expectError:       false,
		},
		{
			name: "inci operator without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "city",
				Operator: data.CriterionOpInci,
				Type:     data.CriterionTypeValue,
				Value:    "york",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "addresses",
			flavor:            FlavorMysql,
			placeholder:       "city_val",
			useCollation:      false,
			expectedStatement: "AND LOWER(CAST(`addresses`.`city` AS CHAR)) LIKE  LOWER(CONCAT('%', CAST(:city_val AS CHAR), '%'))",
			expectedParams:    map[string]string{"city_val": "york"},
			expectError:       false,
		},
		{
			name: "ninc operator without collation (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpNinc,
				Type:     data.CriterionTypeValue,
				Value:    "deleted",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "records",
			flavor:            FlavorMysql,
			placeholder:       "status_val",
			useCollation:      false,
			expectedStatement: "AND CAST(`records`.`status` AS CHAR) NOT LIKE  CONCAT('%', CAST(:status_val AS CHAR), '%')",
			expectedParams:    map[string]string{"status_val": "deleted"},
			expectError:       false,
		},
		{
			name: "with field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "user_name",
				Operator: data.CriterionOpInci,
				Type:     data.CriterionTypeValue,
				Value:    "smith",
			},
			fieldMap:          map[string]string{"user_name": "users"},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`user_name` LIKE  CONCAT('%', CAST(:name_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"name_val": "smith"},
			expectError:       false,
		},
		{
			name: "postgres flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorPostgres,
			placeholder:       "name_val",
			useCollation:      false,
			expectedStatement: `AND CAST("users"."name" AS TEXT) LIKE  CONCAT('%', CAST(:name_val AS TEXT), '%')`,
			expectedParams:    map[string]string{"name_val": "test"},
			expectError:       false,
		},
		{
			name: "field-to-field comparison with collation",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "first_name",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeField,
				Value:    "last_name",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			useCollation:      true,
			expectedStatement: "AND `users`.`first_name` LIKE  CONCAT('%', CAST(`users`.`last_name` AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field-to-field comparison without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "description",
				Operator: data.CriterionOpInci,
				Type:     data.CriterionTypeField,
				Value:    "keywords",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			useCollation:      false,
			expectedStatement: "AND LOWER(CAST(`products`.`description` AS CHAR)) LIKE  LOWER(CONCAT('%', CAST(`products`.`keywords` AS CHAR), '%'))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name:              "nil criterion",
			criterion:         nil,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToContainsClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder, tt.useCollation)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToContainsClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CriterionToContainsClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToContainsClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToContainsClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToContainsClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("CriterionToContainsClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestCriterionToBeginsClause tests the CriterionToBeginsClause function
func TestCriterionToBeginsClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         *data.StringCriterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		useCollation      bool
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "begins operator with collation",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeValue,
				Value:    "John",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`name` LIKE  CONCAT(CAST(:name_val AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"name_val": "John"},
			expectError:       false,
		},
		{
			name: "beginsi operator with collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "title",
				Operator: data.CriterionOpBeginsi,
				Type:     data.CriterionTypeValue,
				Value:    "mr",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "people",
			flavor:            FlavorMysql,
			placeholder:       "title_val",
			useCollation:      true,
			expectedStatement: "AND `people`.`title` LIKE  CONCAT(CAST(:title_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"title_val": "mr"},
			expectError:       false,
		},
		{
			name: "nbegins operator with collation (not begins with)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpNbegins,
				Type:     data.CriterionTypeValue,
				Value:    "spam",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`email` NOT LIKE  CONCAT(CAST(:email_val AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"email_val": "spam"},
			expectError:       false,
		},
		{
			name: "nbeginsi operator with collation (not begins with, case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "username",
				Operator: data.CriterionOpNbeginsi,
				Type:     data.CriterionTypeValue,
				Value:    "admin",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "accounts",
			flavor:            FlavorMysql,
			placeholder:       "user_val",
			useCollation:      true,
			expectedStatement: "OR `accounts`.`username` NOT LIKE  CONCAT(CAST(:user_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"user_val": "admin"},
			expectError:       false,
		},
		{
			name: "begins operator without collation (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "code",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeValue,
				Value:    "ABC",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "code_val",
			useCollation:      false,
			expectedStatement: "AND CAST(`products`.`code` AS CHAR) LIKE  CONCAT(CAST(:code_val AS CHAR), '%')",
			expectedParams:    map[string]string{"code_val": "ABC"},
			expectError:       false,
		},
		{
			name: "beginsi operator without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "city",
				Operator: data.CriterionOpBeginsi,
				Type:     data.CriterionTypeValue,
				Value:    "new",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "addresses",
			flavor:            FlavorMysql,
			placeholder:       "city_val",
			useCollation:      false,
			expectedStatement: "AND LOWER(CAST(`addresses`.`city` AS CHAR)) LIKE  LOWER(CONCAT(CAST(:city_val AS CHAR), '%'))",
			expectedParams:    map[string]string{"city_val": "new"},
			expectError:       false,
		},
		{
			name: "nbegins operator without collation (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpNbegins,
				Type:     data.CriterionTypeValue,
				Value:    "temp",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "records",
			flavor:            FlavorMysql,
			placeholder:       "status_val",
			useCollation:      false,
			expectedStatement: "AND CAST(`records`.`status` AS CHAR) NOT LIKE  CONCAT(CAST(:status_val AS CHAR), '%')",
			expectedParams:    map[string]string{"status_val": "temp"},
			expectError:       false,
		},
		{
			name: "with field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "last_name",
				Operator: data.CriterionOpBeginsi,
				Type:     data.CriterionTypeValue,
				Value:    "smith",
			},
			fieldMap:          map[string]string{"last_name": "users"},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "AND `users`.`last_name` LIKE  CONCAT(CAST(:name_val AS CHAR), '%') COLLATE utf8mb4_0900_ai_ci",
			expectedParams:    map[string]string{"name_val": "smith"},
			expectError:       false,
		},
		{
			name: "postgres flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorPostgres,
			placeholder:       "name_val",
			useCollation:      false,
			expectedStatement: `AND CAST("users"."name" AS TEXT) LIKE  CONCAT(CAST(:name_val AS TEXT), '%')`,
			expectedParams:    map[string]string{"name_val": "test"},
			expectError:       false,
		},
		{
			name: "field-to-field comparison with collation",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "first_name",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeField,
				Value:    "last_name",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			useCollation:      true,
			expectedStatement: "AND `users`.`first_name` LIKE  CONCAT(CAST(`users`.`last_name` AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field-to-field comparison without collation (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "city",
				Operator: data.CriterionOpBeginsi,
				Type:     data.CriterionTypeField,
				Value:    "region",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "addresses",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			useCollation:      false,
			expectedStatement: "AND LOWER(CAST(`addresses`.`city` AS CHAR)) LIKE  LOWER(CONCAT(CAST(`addresses`.`region` AS CHAR), '%'))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name:              "nil criterion",
			criterion:         nil,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			useCollation:      true,
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToBeginsClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder, tt.useCollation)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToBeginsClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CriterionToBeginsClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToBeginsClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToBeginsClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToBeginsClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("CriterionToBeginsClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestCriterionToRegexClause tests the CriterionToRegexClause function
func TestCriterionToRegexClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         *data.StringCriterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "re operator with MySQL flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^[a-z]+@example\\.com$",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email_pattern",
			expectedStatement: "AND CAST(`users`.`email` AS CHAR) REGEXP CAST(:email_pattern AS CHAR)",
			expectedParams:    map[string]string{"email_pattern": "^[a-z]+@example\\.com$"},
			expectError:       false,
		},
		{
			name: "re operator with PostgreSQL flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "phone",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^\\+1-\\d{3}-\\d{3}-\\d{4}$",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "contacts",
			flavor:            FlavorPostgres,
			placeholder:       "phone_pattern",
			expectedStatement: `AND CAST("contacts"."phone" AS TEXT) ~ CAST(:phone_pattern AS TEXT)`,
			expectedParams:    map[string]string{"phone_pattern": "^\\+1-\\d{3}-\\d{3}-\\d{4}$"},
			expectError:       false,
		},
		{
			name: "re operator with BigQuery flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "zipcode",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^\\d{5}(-\\d{4})?$",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "addresses",
			flavor:            FlavorBigQuery,
			placeholder:       "zip_pattern",
			expectedStatement: "AND REGEXP_CONTAINS(CAST(`addresses`.`zipcode` AS CHAR), CAST(:zip_pattern AS CHAR))",
			expectedParams:    map[string]string{"zip_pattern": "^\\d{5}(-\\d{4})?$"},
			expectError:       false,
		},
		{
			name: "re operator with OR logic",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "username",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^admin.*",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "user_pattern",
			expectedStatement: "OR CAST(`users`.`username` AS CHAR) REGEXP CAST(:user_pattern AS CHAR)",
			expectedParams:    map[string]string{"user_pattern": "^admin.*"},
			expectError:       false,
		},
		{
			name: "re operator with field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "product_code",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^[A-Z]{3}-\\d{4}$",
			},
			fieldMap:          map[string]string{"product_code": "products"},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "code_pattern",
			expectedStatement: "AND CAST(`products`.`product_code` AS CHAR) REGEXP CAST(:code_pattern AS CHAR)",
			expectedParams:    map[string]string{"code_pattern": "^[A-Z]{3}-\\d{4}$"},
			expectError:       false,
		},
		{
			name: "field-to-field regex comparison with MySQL",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "description",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeField,
				Value:    "pattern_field",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			expectedStatement: "AND CAST(`products`.`description` AS CHAR) REGEXP CAST(`products`.`pattern_field` AS CHAR)",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field-to-field regex comparison with PostgreSQL",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "text",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeField,
				Value:    "regex_pattern",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "documents",
			flavor:            FlavorPostgres,
			placeholder:       "unused",
			expectedStatement: `AND CAST("documents"."text" AS TEXT) ~ CAST("documents"."regex_pattern" AS TEXT)`,
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field-to-field regex comparison with BigQuery",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "content",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeField,
				Value:    "search_pattern",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "articles",
			flavor:            FlavorBigQuery,
			placeholder:       "unused",
			expectedStatement: "AND REGEXP_CONTAINS(CAST(`articles`.`content` AS CHAR), CAST(`articles`.`search_pattern` AS CHAR))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "complex regex pattern",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "url",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^https?://[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}(/.*)?$",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "links",
			flavor:            FlavorMysql,
			placeholder:       "url_pattern",
			expectedStatement: "AND CAST(`links`.`url` AS CHAR) REGEXP CAST(:url_pattern AS CHAR)",
			expectedParams:    map[string]string{"url_pattern": "^https?://[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}(/.*)?$"},
			expectError:       false,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name:              "nil criterion",
			criterion:         nil,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "pattern",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToRegexClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToRegexClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CriterionToRegexClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToRegexClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToRegexClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToRegexClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("CriterionToRegexClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestCriterionToRelativeClause tests the CriterionToRelativeClause function
func TestCriterionToRelativeClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         *data.StringCriterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		castType          string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "lt operator with numeric value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "age",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "18",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "age_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`users`.`age` AS DECIMAL(65,0)) < CAST(:age_val AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"age_val": "18"},
			expectError:       false,
		},
		{
			name: "gt operator with numeric value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "price",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeValue,
				Value:    "100.50",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "price_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`products`.`price` AS DECIMAL(65,0)) > CAST(:price_val AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"price_val": "100.50"},
			expectError:       false,
		},
		{
			name: "le operator with date value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "birth_date",
				Operator: data.CriterionOpLe,
				Type:     data.CriterionTypeValue,
				Value:    "2000-01-01",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "date_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`users`.`birth_date` AS DATE) <= CAST(:date_val AS DATE)",
			expectedParams:    map[string]string{"date_val": "2000-01-01"},
			expectError:       false,
		},
		{
			name: "ge operator with datetime value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "created_at",
				Operator: data.CriterionOpGe,
				Type:     data.CriterionTypeValue,
				Value:    "2024-01-15 14:30:00",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "created_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`orders`.`created_at` AS DATETIME) >= CAST(:created_val AS DATETIME)",
			expectedParams:    map[string]string{"created_val": "2024-01-15 14:30:00"},
			expectError:       false,
		},
		{
			name: "lt operator with datetime with microseconds",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "updated_at",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "2024-01-15 14:30:00.123456",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "logs",
			flavor:            FlavorMysql,
			placeholder:       "updated_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`logs`.`updated_at` AS DATETIME) < CAST(:updated_val AS DATETIME)",
			expectedParams:    map[string]string{"updated_val": "2024-01-15 14:30:00.123456"},
			expectError:       false,
		},
		{
			name: "gt operator with time value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "start_time",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeValue,
				Value:    "09:00:00",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "schedules",
			flavor:            FlavorMysql,
			placeholder:       "time_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`schedules`.`start_time` AS TIME) > CAST(:time_val AS TIME)",
			expectedParams:    map[string]string{"time_val": "09:00:00"},
			expectError:       false,
		},
		{
			name: "lt operator with string value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "Smith",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`users`.`name` AS CHAR) < CAST(:name_val AS CHAR)",
			expectedParams:    map[string]string{"name_val": "Smith"},
			expectError:       false,
		},
		{
			name: "field to field comparison - start_date < end_date",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "start_date",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeField,
				Value:    "end_date",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "events",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			castType:          DateCast, // Explicitly specify DATE for field-to-field
			expectedStatement: "AND CAST(`events`.`start_date` AS DATE) < CAST(`events`.`end_date` AS DATE)",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field to field comparison - capacity > min_required (no cast)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "capacity",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeField,
				Value:    "min_required",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "venues",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			castType:          "", // Empty = no cast for field-to-field (trusts schema)
			expectedStatement: "AND `venues`.`capacity` > `venues`.`min_required`",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "field to field comparison - price_usd > price_eur (explicit decimal cast)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "price_usd",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeField,
				Value:    "price_eur",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "unused",
			castType:          DecimalCast, // Explicit cast for numeric comparison
			expectedStatement: "AND CAST(`products`.`price_usd` AS DECIMAL(65,0)) > CAST(`products`.`price_eur` AS DECIMAL(65,0))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "OR logic with gt operator",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "score",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeValue,
				Value:    "90",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "students",
			flavor:            FlavorMysql,
			placeholder:       "score_val",
			castType:          "", // Auto-detect
			expectedStatement: "OR CAST(`students`.`score` AS DECIMAL(65,0)) > CAST(:score_val AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"score_val": "90"},
			expectError:       false,
		},
		{
			name: "with field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "user_age",
				Operator: data.CriterionOpGe,
				Type:     data.CriterionTypeValue,
				Value:    "21",
			},
			fieldMap:          map[string]string{"user_age": "users"},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "age_val",
			castType:          "", // Auto-detect
			expectedStatement: "AND CAST(`users`.`user_age` AS DECIMAL(65,0)) >= CAST(:age_val AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"age_val": "21"},
			expectError:       false,
		},
		{
			name: "postgres flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "age",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "65",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorPostgres,
			placeholder:       "age_val",
			castType:          "", // Auto-detect
			expectedStatement: `AND CAST("users"."age" AS DECIMAL(65,0)) < CAST(:age_val AS DECIMAL(65,0))`,
			expectedParams:    map[string]string{"age_val": "65"},
			expectError:       false,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name_val",
			castType:          "",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name:              "nil criterion",
			criterion:         nil,
			fieldMap:          map[string]string{},
			castType:          "",
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "val",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToRelativeClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder, tt.castType)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToRelativeClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("CriterionToRelativeClause() unexpected error: %v", err)
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToRelativeClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToRelativeClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedVal := range tt.expectedParams {
				if actualVal, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToRelativeClause() missing parameter %q", key)
				} else if actualVal != expectedVal {
					t.Errorf("CriterionToRelativeClause() parameter %q = %q, want %q", key, actualVal, expectedVal)
				}
			}
		})
	}
}

// TestBuildRelativeClause tests the buildRelativeClause helper function
func TestBuildRelativeClause(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		comparand string
		op        string
		castType  string
		logic     string
		expected  string
	}{
		{
			name:      "less than with decimal",
			fieldName: "`users`.`age`",
			comparand: ":age_val",
			op:        "<",
			castType:  DecimalCast,
			logic:     "AND",
			expected:  "AND CAST(`users`.`age` AS DECIMAL(65,0)) < CAST(:age_val AS DECIMAL(65,0))",
		},
		{
			name:      "greater than with date",
			fieldName: "`events`.`start_date`",
			comparand: ":date_val",
			op:        ">",
			castType:  DateCast,
			logic:     "AND",
			expected:  "AND CAST(`events`.`start_date` AS DATE) > CAST(:date_val AS DATE)",
		},
		{
			name:      "less than or equal with datetime",
			fieldName: "`logs`.`created_at`",
			comparand: ":created_val",
			op:        "<=",
			castType:  DateTimeCast,
			logic:     "AND",
			expected:  "AND CAST(`logs`.`created_at` AS DATETIME) <= CAST(:created_val AS DATETIME)",
		},
		{
			name:      "greater than or equal with time",
			fieldName: "`schedules`.`start_time`",
			comparand: ":time_val",
			op:        ">=",
			castType:  TimeCast,
			logic:     "AND",
			expected:  "AND CAST(`schedules`.`start_time` AS TIME) >= CAST(:time_val AS TIME)",
		},
		{
			name:      "less than with string",
			fieldName: "`users`.`name`",
			comparand: ":name_val",
			op:        "<",
			castType:  StringCast,
			logic:     "AND",
			expected:  "AND CAST(`users`.`name` AS CHAR) < CAST(:name_val AS CHAR)",
		},
		{
			name:      "OR logic with greater than",
			fieldName: "`products`.`price`",
			comparand: ":price_val",
			op:        ">",
			castType:  DecimalCast,
			logic:     "OR",
			expected:  "OR CAST(`products`.`price` AS DECIMAL(65,0)) > CAST(:price_val AS DECIMAL(65,0))",
		},
		{
			name:      "field to field comparison",
			fieldName: "`events`.`start_date`",
			comparand: "`events`.`end_date`",
			op:        "<",
			castType:  DateCast,
			logic:     "AND",
			expected:  "AND CAST(`events`.`start_date` AS DATE) < CAST(`events`.`end_date` AS DATE)",
		},
		{
			name:      "postgres field names",
			fieldName: `"users"."age"`,
			comparand: ":age_val",
			op:        ">=",
			castType:  DecimalCast,
			logic:     "AND",
			expected:  `AND CAST("users"."age" AS DECIMAL(65,0)) >= CAST(:age_val AS DECIMAL(65,0))`,
		},
		{
			name:      "no cast - field to field comparison",
			fieldName: "`venues`.`capacity`",
			comparand: "`venues`.`min_required`",
			op:        ">",
			castType:  "", // Empty = no cast
			logic:     "AND",
			expected:  "AND `venues`.`capacity` > `venues`.`min_required`",
		},
		{
			name:      "no cast - postgres field names",
			fieldName: `"events"."start_date"`,
			comparand: `"events"."end_date"`,
			op:        "<",
			castType:  "", // Empty = no cast
			logic:     "OR",
			expected:  `OR "events"."start_date" < "events"."end_date"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildRelativeClause(tt.fieldName, tt.comparand, tt.op, tt.castType, tt.logic)
			if result != tt.expected {
				t.Errorf("buildRelativeClause() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestCriterionToInClause tests the CriterionToInClause function
func TestCriterionToInClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         *data.StringCriterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "in operator with multiple values (case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "color",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "Red,Blue,Green",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "color",
			expectedStatement: "AND CAST(`products`.`color` AS CHAR) IN (CAST(:color_0 AS CHAR), CAST(:color_1 AS CHAR), CAST(:color_2 AS CHAR))",
			expectedParams:    map[string]string{"color_0": "Red", "color_1": "Blue", "color_2": "Green"},
			expectError:       false,
		},
		{
			name: "ini operator with multiple values (case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpIni,
				Type:     data.CriterionTypeValue,
				Value:    "active,pending,approved",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "AND LOWER(CAST(`orders`.`status` AS CHAR)) IN (LOWER(CAST(:status_0 AS CHAR)), LOWER(CAST(:status_1 AS CHAR)), LOWER(CAST(:status_2 AS CHAR)))",
			expectedParams:    map[string]string{"status_0": "active", "status_1": "pending", "status_2": "approved"},
			expectError:       false,
		},
		{
			name: "nin operator with multiple values (NOT IN, case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "type",
				Operator: data.CriterionOpNin,
				Type:     data.CriterionTypeValue,
				Value:    "spam,test,deleted",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "records",
			flavor:            FlavorMysql,
			placeholder:       "type",
			expectedStatement: "AND CAST(`records`.`type` AS CHAR) NOT IN (CAST(:type_0 AS CHAR), CAST(:type_1 AS CHAR), CAST(:type_2 AS CHAR))",
			expectedParams:    map[string]string{"type_0": "spam", "type_1": "test", "type_2": "deleted"},
			expectError:       false,
		},
		{
			name: "nini operator with multiple values (NOT IN, case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "role",
				Operator: data.CriterionOpNini,
				Type:     data.CriterionTypeValue,
				Value:    "guest,anonymous",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "role",
			expectedStatement: "OR LOWER(CAST(`users`.`role` AS CHAR)) NOT IN (LOWER(CAST(:role_0 AS CHAR)), LOWER(CAST(:role_1 AS CHAR)))",
			expectedParams:    map[string]string{"role_0": "guest", "role_1": "anonymous"},
			expectError:       false,
		},
		{
			name: "in operator with single value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "country",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "USA",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "addresses",
			flavor:            FlavorMysql,
			placeholder:       "country",
			expectedStatement: "AND CAST(`addresses`.`country` AS CHAR) IN (CAST(:country_0 AS CHAR))",
			expectedParams:    map[string]string{"country_0": "USA"},
			expectError:       false,
		},
		{
			name: "in operator with values containing spaces",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "size",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    " Small , Medium , Large ",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "size",
			expectedStatement: "AND CAST(`products`.`size` AS CHAR) IN (CAST(:size_0 AS CHAR), CAST(:size_1 AS CHAR), CAST(:size_2 AS CHAR))",
			expectedParams:    map[string]string{"size_0": "Small", "size_1": "Medium", "size_2": "Large"},
			expectError:       false,
		},
		{
			name: "in operator with field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "product_status",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "available,in_stock",
			},
			fieldMap:          map[string]string{"product_status": "inventory"},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "AND CAST(`inventory`.`product_status` AS CHAR) IN (CAST(:status_0 AS CHAR), CAST(:status_1 AS CHAR))",
			expectedParams:    map[string]string{"status_0": "available", "status_1": "in_stock"},
			expectError:       false,
		},
		{
			name: "in operator with PostgreSQL flavor",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "category",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "electronics,books,toys",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorPostgres,
			placeholder:       "cat",
			expectedStatement: `AND CAST("products"."category" AS TEXT) IN (CAST(:cat_0 AS TEXT), CAST(:cat_1 AS TEXT), CAST(:cat_2 AS TEXT))`,
			expectedParams:    map[string]string{"cat_0": "electronics", "cat_1": "books", "cat_2": "toys"},
			expectError:       false,
		},
		{
			name: "in operator with field type (field-to-field comparison, case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeField,
				Value:    "field1,field2,field3",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "AND CAST(`users`.`status` AS CHAR) IN (CAST(`users`.`field1` AS CHAR), CAST(`users`.`field2` AS CHAR), CAST(`users`.`field3` AS CHAR))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "ini operator with field type (field-to-field comparison, case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpIni,
				Type:     data.CriterionTypeField,
				Value:    "alias1,alias2",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "contacts",
			flavor:            FlavorMysql,
			placeholder:       "name",
			expectedStatement: "AND LOWER(CAST(`contacts`.`name` AS CHAR)) IN (LOWER(CAST(`contacts`.`alias1` AS CHAR)), LOWER(CAST(`contacts`.`alias2` AS CHAR)))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "nin operator with field type (field-to-field comparison, NOT IN, case sensitive)",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "current_status",
				Operator: data.CriterionOpNin,
				Type:     data.CriterionTypeField,
				Value:    "previous_status,archived_status",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "records",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "OR CAST(`records`.`current_status` AS CHAR) NOT IN (CAST(`records`.`previous_status` AS CHAR), CAST(`records`.`archived_status` AS CHAR))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "nini operator with field type (field-to-field comparison, NOT IN, case insensitive)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpNini,
				Type:     data.CriterionTypeField,
				Value:    "backup_email,temp_email",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email",
			expectedStatement: "AND LOWER(CAST(`users`.`email` AS CHAR)) NOT IN (LOWER(CAST(`users`.`backup_email` AS CHAR)), LOWER(CAST(`users`.`temp_email` AS CHAR)))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "in operator with field type and field mapping",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "user_status",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeField,
				Value:    "account_status,profile_status",
			},
			fieldMap:          map[string]string{"user_status": "accounts", "account_status": "accounts", "profile_status": "profiles"},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "AND CAST(`accounts`.`user_status` AS CHAR) IN (CAST(`accounts`.`account_status` AS CHAR), CAST(`profiles`.`profile_status` AS CHAR))",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name:              "nil criterion",
			criterion:         nil,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "status",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name: "unsupported operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq, // Not an IN operator
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToInClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToInClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CriterionToInClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToInClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToInClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToInClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("CriterionToInClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// TestCriterionToSqlClause tests the CriterionToSqlClause dispatcher function
func TestCriterionToSqlClause(t *testing.T) {
	tests := []struct {
		name              string
		criterion         data.Criterion
		fieldMap          map[string]string
		defaultTable      string
		flavor            string
		placeholder       string
		useCollation      bool
		castType          string
		expectedStatement string
		expectedParams    map[string]string
		expectError       bool
	}{
		{
			name: "bool operator - routes to CriterionToBooleanClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "active",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "true",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "active",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND `users`.`active` IS NOT NULL AND `users`.`active` IS NOT FALSE",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
		{
			name: "eq operator - routes to CriterionToDirectClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "John",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name",
			useCollation:      true,
			castType:          "",
			expectedStatement: "AND `users`.`name` =  CAST(:name AS CHAR) COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"name": "John"},
			expectError:       false,
		},
		{
			name: "lt operator - routes to CriterionToRelativeClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "age",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "30",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "age",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`users`.`age` AS DECIMAL(65,0)) < CAST(:age AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"age": "30"},
			expectError:       false,
		},
		{
			name: "inc operator - routes to CriterionToContainsClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "@example.com",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email",
			useCollation:      true,
			castType:          "",
			expectedStatement: "AND `users`.`email` LIKE  CONCAT('%', CAST(:email AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"email": "@example.com"},
			expectError:       false,
		},
		{
			name: "begins operator - routes to CriterionToBeginsClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "name",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeValue,
				Value:    "John",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "name",
			useCollation:      true,
			castType:          "",
			expectedStatement: "AND `users`.`name` LIKE  CONCAT(CAST(:name AS CHAR), '%') COLLATE utf8mb4_0900_as_cs",
			expectedParams:    map[string]string{"name": "John"},
			expectError:       false,
		},
		{
			name: "re operator - routes to CriterionToRegexClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "email",
				Operator: data.CriterionOpRe,
				Type:     data.CriterionTypeValue,
				Value:    "^[a-z]+@example\\.com$",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`users`.`email` AS CHAR) REGEXP CAST(:email AS CHAR)",
			expectedParams:    map[string]string{"email": "^[a-z]+@example\\.com$"},
			expectError:       false,
		},
		{
			name: "in operator - routes to CriterionToInClause",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "active,pending,approved",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "status",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`orders`.`status` AS CHAR) IN (CAST(:status_0 AS CHAR), CAST(:status_1 AS CHAR), CAST(:status_2 AS CHAR))",
			expectedParams:    map[string]string{"status_0": "active", "status_1": "pending", "status_2": "approved"},
			expectError:       false,
		},
		{
			name: "eqi operator with OR logic - routes to CriterionToDirectClause",
			criterion: &data.StringCriterion{
				Logic:    "OR",
				Key:      "color",
				Operator: data.CriterionOpEqi,
				Type:     data.CriterionTypeValue,
				Value:    "Red",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "color",
			useCollation:      false,
			castType:          "",
			expectedStatement: "OR LOWER(CAST(`products`.`color` AS CHAR )) =  LOWER(CAST(:color AS CHAR))",
			expectedParams:    map[string]string{"color": "Red"},
			expectError:       false,
		},
		{
			name: "gt operator with explicit cast type",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "price",
				Operator: data.CriterionOpGt,
				Type:     data.CriterionTypeValue,
				Value:    "100.50",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "price",
			useCollation:      false,
			castType:          DecimalCast,
			expectedStatement: "AND CAST(`products`.`price` AS DECIMAL(65,0)) > CAST(:price AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"price": "100.50"},
			expectError:       false,
		},
		{
			name: "postgres flavor with eq operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "username",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "admin",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorPostgres,
			placeholder:       "username",
			useCollation:      false,
			castType:          "",
			expectedStatement: `AND CAST("users"."username" AS TEXT) =  CAST(:username AS TEXT)`,
			expectedParams:    map[string]string{"username": "admin"},
			expectError:       false,
		},
		{
			name: "field mapping with inc operator",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "user_email",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "test",
			},
			fieldMap:          map[string]string{"user_email": "accounts"},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "email",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`accounts`.`user_email` AS CHAR) LIKE  CONCAT('%', CAST(:email AS CHAR), '%')",
			expectedParams:    map[string]string{"email": "test"},
			expectError:       false,
		},
		{
			name:              "nil criterion returns error",
			criterion:         nil,
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "field",
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		{
			name: "unsupported operator returns error",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "field",
				Operator: "invalid_op",
				Type:     data.CriterionTypeValue,
				Value:    "value",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "field",
			useCollation:      false,
			castType:          "",
			expectedStatement: "",
			expectedParams:    nil,
			expectError:       true,
		},
		// Additional tests specifically for parameter validation
		{
			name: "eq operator - verify parameter key matches placeholder",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpEq,
				Type:     data.CriterionTypeValue,
				Value:    "active",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "status_param",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`orders`.`status` AS CHAR) =  CAST(:status_param AS CHAR)",
			expectedParams:    map[string]string{"status_param": "active"},
			expectError:       false,
		},
		{
			name: "in operator - verify numbered parameters (status_0, status_1, status_2)",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "status",
				Operator: data.CriterionOpIn,
				Type:     data.CriterionTypeValue,
				Value:    "pending,approved,completed",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "orders",
			flavor:            FlavorMysql,
			placeholder:       "status",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`orders`.`status` AS CHAR) IN (CAST(:status_0 AS CHAR), CAST(:status_1 AS CHAR), CAST(:status_2 AS CHAR))",
			expectedParams:    map[string]string{"status_0": "pending", "status_1": "approved", "status_2": "completed"},
			expectError:       false,
		},
		{
			name: "ini operator - verify numbered parameters with case insensitive",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "color",
				Operator: data.CriterionOpIni,
				Type:     data.CriterionTypeValue,
				Value:    "Red,Blue",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "color_val",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND LOWER(CAST(`products`.`color` AS CHAR)) IN (LOWER(CAST(:color_val_0 AS CHAR)), LOWER(CAST(:color_val_1 AS CHAR)))",
			expectedParams:    map[string]string{"color_val_0": "Red", "color_val_1": "Blue"},
			expectError:       false,
		},
		{
			name: "lt operator - verify parameter value is preserved exactly",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "price",
				Operator: data.CriterionOpLt,
				Type:     data.CriterionTypeValue,
				Value:    "99.99",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "products",
			flavor:            FlavorMysql,
			placeholder:       "price_limit",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`products`.`price` AS DECIMAL(65,0)) < CAST(:price_limit AS DECIMAL(65,0))",
			expectedParams:    map[string]string{"price_limit": "99.99"},
			expectError:       false,
		},
		{
			name: "inc operator - verify parameter value with special characters",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "description",
				Operator: data.CriterionOpInc,
				Type:     data.CriterionTypeValue,
				Value:    "test@example.com",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "items",
			flavor:            FlavorMysql,
			placeholder:       "desc_search",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`items`.`description` AS CHAR) LIKE  CONCAT('%', CAST(:desc_search AS CHAR), '%')",
			expectedParams:    map[string]string{"desc_search": "test@example.com"},
			expectError:       false,
		},
		{
			name: "begins operator - verify parameter with empty value",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "prefix",
				Operator: data.CriterionOpBegins,
				Type:     data.CriterionTypeValue,
				Value:    "",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "codes",
			flavor:            FlavorMysql,
			placeholder:       "prefix_val",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND CAST(`codes`.`prefix` AS CHAR) LIKE  CONCAT(CAST(:prefix_val AS CHAR), '%')",
			expectedParams:    map[string]string{"prefix_val": ""},
			expectError:       false,
		},
		{
			name: "bool operator - verify no parameters returned",
			criterion: &data.StringCriterion{
				Logic:    "AND",
				Key:      "is_active",
				Operator: data.CriterionOpBool,
				Type:     data.CriterionTypeValue,
				Value:    "false",
			},
			fieldMap:          map[string]string{},
			defaultTable:      "users",
			flavor:            FlavorMysql,
			placeholder:       "active",
			useCollation:      false,
			castType:          "",
			expectedStatement: "AND (`users`.`is_active` IS NULL OR `users`.`is_active` IS FALSE)",
			expectedParams:    map[string]string{},
			expectError:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CriterionToSqlClause(tt.criterion, tt.fieldMap, tt.defaultTable, tt.flavor, tt.placeholder, tt.useCollation, tt.castType)

			if tt.expectError {
				if err == nil {
					t.Errorf("CriterionToSqlClause() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CriterionToSqlClause() unexpected error: %v", err)
				return
			}

			if result.Statement != tt.expectedStatement {
				t.Errorf("CriterionToSqlClause() statement = %q, want %q", result.Statement, tt.expectedStatement)
			}

			if len(result.Parameters) != len(tt.expectedParams) {
				t.Errorf("CriterionToSqlClause() parameters count = %d, want %d", len(result.Parameters), len(tt.expectedParams))
			}

			for key, expectedValue := range tt.expectedParams {
				if actualValue, ok := result.Parameters[key]; !ok {
					t.Errorf("CriterionToSqlClause() missing parameter %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("CriterionToSqlClause() parameter %q = %q, want %q", key, actualValue, expectedValue)
				}
			}
		})
	}
}
