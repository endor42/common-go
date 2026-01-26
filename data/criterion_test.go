package data

import (
	"testing"
)

// TestNewStringCriterion tests the primary constructor with default AND logic and value type
func TestNewStringCriterion(t *testing.T) {
	c, err := NewStringCriterion("name", CriterionOpEq, "Bob")
	if err != nil {
		t.Fatalf("NewStringCriterion failed: %v", err)
	}

	if c.Logic != CriterionLogicIntersection {
		t.Errorf("Expected logic 'AND', got '%s'", c.Logic)
	}
	if c.Key != "name" {
		t.Errorf("Expected key 'name', got '%s'", c.Key)
	}
	if c.Operator != CriterionOpEq {
		t.Errorf("Expected operator 'eq', got '%s'", c.Operator)
	}
	if c.Type != CriterionTypeValue {
		t.Errorf("Expected type 'value', got '%s'", c.Type)
	}
	if c.Value != "Bob" {
		t.Errorf("Expected value 'Bob', got '%s'", c.Value)
	}
}

// TestNewStringCriterionOr tests OR logic constructor
func TestNewStringCriterionOr(t *testing.T) {
	c, err := NewStringCriterionOr("age", CriterionOpGt, "18")
	if err != nil {
		t.Fatalf("NewStringCriterionOr failed: %v", err)
	}

	if c.Logic != CriterionLogicUnion {
		t.Errorf("Expected logic 'OR', got '%s'", c.Logic)
	}
	if c.Type != CriterionTypeValue {
		t.Errorf("Expected type 'value', got '%s'", c.Type)
	}
}

// TestNewStringCriterionField tests field comparison constructor
func TestNewStringCriterionField(t *testing.T) {
	c, err := NewStringCriterionField("firstName", CriterionOpEq, "lastName")
	if err != nil {
		t.Fatalf("NewStringCriterionField failed: %v", err)
	}

	if c.Logic != CriterionLogicIntersection {
		t.Errorf("Expected logic 'AND', got '%s'", c.Logic)
	}
	if c.Type != CriterionTypeField {
		t.Errorf("Expected type 'field', got '%s'", c.Type)
	}
	if c.Value != "lastName" {
		t.Errorf("Expected value 'lastName', got '%s'", c.Value)
	}
}

// TestNewStringCriterionFieldOr tests field comparison with OR logic
func TestNewStringCriterionFieldOr(t *testing.T) {
	c, err := NewStringCriterionFieldOr("startDate", CriterionOpLt, "endDate")
	if err != nil {
		t.Fatalf("NewStringCriterionFieldOr failed: %v", err)
	}

	if c.Logic != CriterionLogicUnion {
		t.Errorf("Expected logic 'OR', got '%s'", c.Logic)
	}
	if c.Type != CriterionTypeField {
		t.Errorf("Expected type 'field', got '%s'", c.Type)
	}
}

// TestNewStringCriterionFull tests full control constructor
func TestNewStringCriterionFull(t *testing.T) {
	tests := []struct {
		name          string
		logic         string
		key           string
		operator      string
		criterionType string
		value         string
		wantErr       bool
	}{
		{"Valid AND value", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Valid OR field", CriterionLogicUnion, "firstName", CriterionOpEq, CriterionTypeField, "lastName", false},
		{"Empty key", CriterionLogicIntersection, "", CriterionOpEq, CriterionTypeValue, "Bob", true},
		{"Invalid logic", "INVALID", "name", CriterionOpEq, CriterionTypeValue, "Bob", true},
		{"Invalid operator", CriterionLogicIntersection, "name", "invalid", CriterionTypeValue, "Bob", true},
		{"Invalid type", CriterionLogicIntersection, "name", CriterionOpEq, "invalid", "Bob", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewStringCriterionFull(tt.logic, tt.key, tt.operator, tt.criterionType, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStringCriterionFull() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if c.Logic != tt.logic {
					t.Errorf("Logic = '%s', expected '%s'", c.Logic, tt.logic)
				}
				if c.Key != tt.key {
					t.Errorf("Key = '%s', expected '%s'", c.Key, tt.key)
				}
			}
		})
	}
}

// TestStringCriterionToString tests the ToString method
func TestStringCriterionToString(t *testing.T) {
	tests := []struct {
		name     string
		logic    string
		key      string
		operator string
		cType    string
		value    string
		expected string
	}{
		{"Simple AND", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", "AND-name-eq-value-Bob"},
		{"OR logic", CriterionLogicUnion, "age", CriterionOpGt, CriterionTypeValue, "18", "OR-age-gt-value-18"},
		{"Field comparison", CriterionLogicIntersection, "firstName", CriterionOpEq, CriterionTypeField, "lastName", "AND-firstName-eq-field-lastName"},
		{"Value with dashes", CriterionLogicIntersection, "email", CriterionOpEq, CriterionTypeValue, "user@example-domain.com", "AND-email-eq-value-user@example-domain.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewStringCriterionFull(tt.logic, tt.key, tt.operator, tt.cType, tt.value)
			if err != nil {
				t.Fatalf("NewStringCriterionFull failed: %v", err)
			}

			result := c.ToString()
			if result != tt.expected {
				t.Errorf("ToString() = '%s', expected '%s'", result, tt.expected)
			}
		})
	}
}

// TestNewStringCriterionFromString tests parsing from string
func TestNewStringCriterionFromString(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedLogic string
		expectedKey   string
		expectedOp    string
		expectedType  string
		expectedValue string
		wantErr       bool
	}{
		{"Simple AND", "AND-name-eq-value-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"OR logic", "OR-age-gt-value-18", CriterionLogicUnion, "age", CriterionOpGt, CriterionTypeValue, "18", false},
		{"Field comparison", "AND-firstName-eq-field-lastName", CriterionLogicIntersection, "firstname", CriterionOpEq, CriterionTypeField, "lastName", false},
		{"Value with dashes", "AND-email-eq-value-user@example-domain.com", CriterionLogicIntersection, "email", CriterionOpEq, CriterionTypeValue, "user@example-domain.com", false},
		{"Lowercase logic", "and-name-eq-value-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Uppercase key", "AND-NAME-eq-value-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Uppercase operator", "AND-name-EQ-value-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Uppercase type", "AND-name-eq-VALUE-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Mixed case", "and-NAME-EQ-value-Bob", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob", false},
		{"Too few parts", "AND-name-eq", "", "", "", "", "", true},
		{"Invalid format", "invalid", "", "", "", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewStringCriterionFromString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewStringCriterionFromString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if c.Logic != tt.expectedLogic {
					t.Errorf("Logic = '%s', expected '%s'", c.Logic, tt.expectedLogic)
				}
				if c.Key != tt.expectedKey {
					t.Errorf("Key = '%s', expected '%s'", c.Key, tt.expectedKey)
				}
				if c.Operator != tt.expectedOp {
					t.Errorf("Operator = '%s', expected '%s'", c.Operator, tt.expectedOp)
				}
				if c.Type != tt.expectedType {
					t.Errorf("Type = '%s', expected '%s'", c.Type, tt.expectedType)
				}
				if c.Value != tt.expectedValue {
					t.Errorf("Value = '%s', expected '%s'", c.Value, tt.expectedValue)
				}
			}
		})
	}
}

// TestStringCriterionCaseInsensitivity tests that logic, key, operator, and type are case insensitive
func TestStringCriterionCaseInsensitivity(t *testing.T) {
	tests := []struct {
		input1 string
		input2 string
	}{
		{"AND-name-eq-value-Bob", "and-name-eq-value-Bob"},
		{"AND-name-eq-value-Bob", "AND-NAME-eq-value-Bob"},
		{"AND-name-eq-value-Bob", "AND-name-EQ-value-Bob"},
		{"AND-name-eq-value-Bob", "AND-name-eq-VALUE-Bob"},
		{"AND-name-eq-value-Bob", "and-NAME-EQ-value-Bob"},
		{"OR-age-gt-value-18", "or-AGE-GT-VALUE-18"},
	}

	for _, tt := range tests {
		t.Run(tt.input1+" vs "+tt.input2, func(t *testing.T) {
			c1, err1 := NewStringCriterionFromString(tt.input1)
			c2, err2 := NewStringCriterionFromString(tt.input2)

			if err1 != nil || err2 != nil {
				t.Fatalf("NewStringCriterionFromString failed: err1=%v, err2=%v", err1, err2)
			}

			if c1.Logic != c2.Logic {
				t.Errorf("Logic mismatch: '%s' vs '%s'", c1.Logic, c2.Logic)
			}
			if c1.Key != c2.Key {
				t.Errorf("Key mismatch: '%s' vs '%s'", c1.Key, c2.Key)
			}
			if c1.Operator != c2.Operator {
				t.Errorf("Operator mismatch: '%s' vs '%s'", c1.Operator, c2.Operator)
			}
			if c1.Type != c2.Type {
				t.Errorf("Type mismatch: '%s' vs '%s'", c1.Type, c2.Type)
			}
			if c1.Value != c2.Value {
				t.Errorf("Value mismatch: '%s' vs '%s'", c1.Value, c2.Value)
			}
		})
	}
}

// TestStringCriterionValueCaseSensitivity tests that value is case sensitive
func TestStringCriterionValueCaseSensitivity(t *testing.T) {
	c1, err1 := NewStringCriterionFromString("AND-name-eq-value-Bob")
	c2, err2 := NewStringCriterionFromString("AND-name-eq-value-bob")

	if err1 != nil || err2 != nil {
		t.Fatalf("NewStringCriterionFromString failed: err1=%v, err2=%v", err1, err2)
	}

	// Logic, key, operator, type should be the same
	if c1.Logic != c2.Logic {
		t.Errorf("Logic should match: '%s' vs '%s'", c1.Logic, c2.Logic)
	}
	if c1.Key != c2.Key {
		t.Errorf("Key should match: '%s' vs '%s'", c1.Key, c2.Key)
	}
	if c1.Operator != c2.Operator {
		t.Errorf("Operator should match: '%s' vs '%s'", c1.Operator, c2.Operator)
	}
	if c1.Type != c2.Type {
		t.Errorf("Type should match: '%s' vs '%s'", c1.Type, c2.Type)
	}

	// Value should be different (case sensitive)
	if c1.Value == c2.Value {
		t.Errorf("Value should be case sensitive: '%s' should not equal '%s'", c1.Value, c2.Value)
	}
	if c1.Value != "Bob" {
		t.Errorf("Expected value 'Bob', got '%s'", c1.Value)
	}
	if c2.Value != "bob" {
		t.Errorf("Expected value 'bob', got '%s'", c2.Value)
	}
}

// TestStringCriterionRoundTrip tests ToString -> FromString conversion
func TestStringCriterionRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		logic    string
		key      string
		operator string
		cType    string
		value    string
	}{
		{"Simple AND", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "Bob"},
		{"OR logic", CriterionLogicUnion, "age", CriterionOpGt, CriterionTypeValue, "18"},
		{"Field comparison", CriterionLogicIntersection, "firstname", CriterionOpEq, CriterionTypeField, "lastName"},
		{"Value with dashes", CriterionLogicIntersection, "email", CriterionOpEq, CriterionTypeValue, "user@example-domain.com"},
		{"Case sensitive value", CriterionLogicIntersection, "name", CriterionOpEq, CriterionTypeValue, "BobSmith"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original, err := NewStringCriterionFull(tt.logic, tt.key, tt.operator, tt.cType, tt.value)
			if err != nil {
				t.Fatalf("NewStringCriterionFull failed: %v", err)
			}

			str := original.ToString()
			parsed, err := NewStringCriterionFromString(str)
			if err != nil {
				t.Fatalf("NewStringCriterionFromString failed: %v", err)
			}

			if parsed.Logic != original.Logic {
				t.Errorf("Round-trip Logic mismatch: got '%s', expected '%s'", parsed.Logic, original.Logic)
			}
			if parsed.Key != original.Key {
				t.Errorf("Round-trip Key mismatch: got '%s', expected '%s'", parsed.Key, original.Key)
			}
			if parsed.Operator != original.Operator {
				t.Errorf("Round-trip Operator mismatch: got '%s', expected '%s'", parsed.Operator, original.Operator)
			}
			if parsed.Type != original.Type {
				t.Errorf("Round-trip Type mismatch: got '%s', expected '%s'", parsed.Type, original.Type)
			}
			if parsed.Value != original.Value {
				t.Errorf("Round-trip Value mismatch: got '%s', expected '%s'", parsed.Value, original.Value)
			}
		})
	}
}

// TestCriteriaToStrings tests the CriteriaToStrings helper function
func TestCriteriaToStrings(t *testing.T) {
	tests := []struct {
		name     string
		criteria []Criterion
		expected []string
	}{
		{
			name:     "Empty slice",
			criteria: []Criterion{},
			expected: []string{},
		},
		{
			name: "Single criterion",
			criteria: []Criterion{
				StringCriterion{
					Logic:    CriterionLogicIntersection,
					Key:      "name",
					Operator: CriterionOpEq,
					Type:     CriterionTypeValue,
					Value:    "John",
				},
			},
			expected: []string{"AND-name-eq-value-John"},
		},
		{
			name: "Multiple criteria",
			criteria: []Criterion{
				StringCriterion{
					Logic:    CriterionLogicIntersection,
					Key:      "name",
					Operator: CriterionOpEq,
					Type:     CriterionTypeValue,
					Value:    "John",
				},
				StringCriterion{
					Logic:    CriterionLogicUnion,
					Key:      "age",
					Operator: CriterionOpGt,
					Type:     CriterionTypeValue,
					Value:    "18",
				},
				StringCriterion{
					Logic:    CriterionLogicIntersection,
					Key:      "status",
					Operator: CriterionOpEq,
					Type:     CriterionTypeField,
					Value:    "active",
				},
			},
			expected: []string{
				"AND-name-eq-value-John",
				"OR-age-gt-value-18",
				"AND-status-eq-field-active",
			},
		},
		{
			name: "Criteria with hyphens in values",
			criteria: []Criterion{
				StringCriterion{
					Logic:    CriterionLogicIntersection,
					Key:      "user-name",
					Operator: CriterionOpEq,
					Type:     CriterionTypeValue,
					Value:    "john-doe",
				},
			},
			expected: []string{"AND-user-name-eq-value-john-doe"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CriteriaToStrings(tt.criteria)

			if len(result) != len(tt.expected) {
				t.Errorf("CriteriaToStrings() returned %d items, expected %d", len(result), len(tt.expected))
				return
			}

			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("CriteriaToStrings()[%d] = '%s', expected '%s'", i, result[i], expected)
				}
			}
		})
	}
}
