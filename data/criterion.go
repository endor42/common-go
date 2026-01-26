package data

import (
	"fmt"
	"strings"
)

// Criterion represents a single filter condition.
//
// A criterion defines a comparison between a field and a value (or another field).
// For example: "name equals Bob" or "price greater than 100".
//
// # String Format
//
// Criteria use a hyphen-separated format: {logic}-{key}-{operator}-{type}-{value}
//
// Examples:
//   - "AND-name-eq-value-Bob" - name equals "Bob"
//   - "AND-make-eq-value-BMW" - make equals "BMW"
//   - "OR-price-gt-value-100" - price greater than 100 (OR logic)
//   - "AND-age-ge-value-18" - age greater than or equal to 18
//
// # Creating Criteria
//
// Most common (AND logic, value comparison):
//
//	c, _ := data.NewStringCriterion("name", data.CriterionOpEq, "Bob")
//	c, _ := data.NewStringCriterion("make", data.CriterionOpEq, "BMW")
//	c, _ := data.NewStringCriterion("price", data.CriterionOpGt, "100")
//
// For OR logic (creating unions):
//
//	c, _ := data.NewStringCriterionOr("color", data.CriterionOpEq, "red")
//	c, _ := data.NewStringCriterionOr("color", data.CriterionOpEq, "blue")
//	// Results in: color = "red" OR color = "blue"
//
// For field-to-field comparison:
//
//	c, _ := data.NewStringCriterionField("startDate", data.CriterionOpLt, "endDate")
//	// Results in: startDate < endDate
//
// # Parsing from String
//
// Parse criterion strings (case-insensitive except for value):
//
//	c, _ := data.NewStringCriterionFromString("AND-name-eq-value-Bob")
//	c, _ := data.NewStringCriterionFromString("and-NAME-EQ-value-Bob") // Same as above
//	c, _ := data.NewStringCriterionFromString("OR-make-eq-value-BMW")
type Criterion interface {
	GetLogic() string
	GetKey() string
	GetOperator() string
	GetType() string
	GetValue() string
	ToString() string
	Validate() error
}

const (
	CriterionTypeValue = "value" // Value type comparison
	CriterionTypeField = "field" // Field type comparison

	CriterionLogicIntersection = "AND" // Logic Intersection (AND A AND B AND C ...)
	CriterionLogicUnion        = "OR"  // Logic Union (A OR B OR C ...)

	CriterionOpBool     = "bool"     // Boolean comparison, e.g. true or false.
	CriterionOpEq       = "eq"       // Equals comparison (case sensitive).
	CriterionOpEqi      = "eqi"      // Equals comparison (case insensitive).
	CriterionOpNe       = "ne"       // Not equals comparison (case sensitive).
	CriterionOpNei      = "nei"      // Not equals comparison (case insensitive).
	CriterionOpLt       = "lt"       // Less than comparison.
	CriterionOpGt       = "gt"       // Greater than comparison.
	CriterionOpGe       = "ge"       // Greater than or equal to comparison.
	CriterionOpLe       = "le"       // Less than or equal to comparison.
	CriterionOpInc      = "inc"      // Includes (case sensitive).
	CriterionOpInci     = "inci"     // Includes (case insensitive).
	CriterionOpNinc     = "ninc"     // Not includes (case sensitive).
	CriterionOpNinci    = "ninci"    // Not includes (case insensitive).
	CriterionOpRe       = "re"       // Regular expression.
	CriterionOpBegins   = "begins"   // Begins (case sensitive).
	CriterionOpBeginsi  = "beginsi"  // Begins (case insensitive).
	CriterionOpNbegins  = "nbegins"  // Not Begins (case sensitive).
	CriterionOpNbeginsi = "nbeginsi" // Not Begins (case insensitive).
	CriterionOpIn       = "in"       // Comma delimited list of values to match (case sensitive).
	CriterionOpIni      = "ini"      // Comma delimited list of values to match (case insensitive).
	CriterionOpNin      = "nin"      // Comma delimited list of values to not match (case sensitive).
	CriterionOpNini     = "nini"     // Comma delimited list of values to not match (case insensitive).
)

// Validation maps for O(1) lookups
var (
	validCriterionOperators = map[string]bool{
		CriterionOpBool:     true,
		CriterionOpEq:       true,
		CriterionOpEqi:      true,
		CriterionOpNe:       true,
		CriterionOpNei:      true,
		CriterionOpLt:       true,
		CriterionOpGt:       true,
		CriterionOpGe:       true,
		CriterionOpLe:       true,
		CriterionOpInc:      true,
		CriterionOpInci:     true,
		CriterionOpNinc:     true,
		CriterionOpNinci:    true,
		CriterionOpRe:       true,
		CriterionOpBegins:   true,
		CriterionOpBeginsi:  true,
		CriterionOpNbegins:  true,
		CriterionOpNbeginsi: true,
		CriterionOpIn:       true,
		CriterionOpIni:      true,
		CriterionOpNin:      true,
		CriterionOpNini:     true,
	}

	validCriterionLogic = map[string]bool{
		CriterionLogicIntersection: true,
		CriterionLogicUnion:        true,
	}

	validCriterionTypes = map[string]bool{
		CriterionTypeValue: true,
		CriterionTypeField: true,
	}
)

// StringCriterion is a concrete implementation of Criterion using strings.
//
// It represents a single filter condition with all components as strings.
//
// Example criteria:
//   - Find people named "Bob": Logic="AND", Key="name", Operator="eq", Type="value", Value="Bob"
//   - Find BMWs: Logic="AND", Key="make", Operator="eq", Type="value", Value="BMW"
//   - Find expensive items: Logic="AND", Key="price", Operator="gt", Type="value", Value="1000"
type StringCriterion struct {
	Logic    string // "AND" or "OR" - how this criterion combines with the next
	Key      string // Field name (e.g., "name", "make", "price")
	Operator string // Comparison operator (e.g., "eq", "gt", "lt")
	Type     string // "value" for literal values, "field" for field-to-field comparison
	Value    string // The value to compare against (or field name if Type="field")
}

// NewStringCriterion creates a new StringCriterion with AND logic and value type
// This is the primary constructor for the most common use case (99% of cases)
// Example: NewStringCriterion("name", "eq", "Bob") -> "AND-name-eq-value-Bob"
func NewStringCriterion(key, operator, value string) (*StringCriterion, error) {
	return NewStringCriterionFull(CriterionLogicIntersection, key, operator, CriterionTypeValue, value)
}

// NewStringCriterionOr creates a new StringCriterion with OR logic and value type
// Use this when you want to create a union of criteria
// Example: NewStringCriterionOr("name", "eq", "Bob") -> "OR-name-eq-value-Bob"
func NewStringCriterionOr(key, operator, value string) (*StringCriterion, error) {
	return NewStringCriterionFull(CriterionLogicUnion, key, operator, CriterionTypeValue, value)
}

// NewStringCriterionField creates a new StringCriterion for field-to-field comparison with AND logic
// Use this for comparing two fields in the same record
// Example: NewStringCriterionField("firstName", "eq", "lastName") -> "AND-firstName-eq-field-lastName"
func NewStringCriterionField(key, operator, fieldName string) (*StringCriterion, error) {
	return NewStringCriterionFull(CriterionLogicIntersection, key, operator, CriterionTypeField, fieldName)
}

// NewStringCriterionFieldOr creates a new StringCriterion for field-to-field comparison with OR logic
// Example: NewStringCriterionFieldOr("firstName", "eq", "lastName") -> "OR-firstName-eq-field-lastName"
func NewStringCriterionFieldOr(key, operator, fieldName string) (*StringCriterion, error) {
	return NewStringCriterionFull(CriterionLogicUnion, key, operator, CriterionTypeField, fieldName)
}

// NewStringCriterionFull creates a new StringCriterion with full control over all parameters
// This is for edge cases where you need complete control
// For most cases, use NewStringCriterion, NewStringCriterionOr, or NewStringCriterionField instead
func NewStringCriterionFull(logic, key, operator, criterionType, value string) (*StringCriterion, error) {
	c := &StringCriterion{
		Logic:    logic,
		Key:      key,
		Operator: operator,
		Type:     criterionType,
		Value:    value,
	}

	if err := c.Validate(); err != nil {
		return nil, err
	}

	return c, nil
}

// NewStringCriterionFromString parses a criterion string and creates a StringCriterion
// Expected format: {logic}-{key}-{operator}-{type}-{value}
// Logic, key, operator, and type are case insensitive
// Value is case sensitive
// Example: "AND-name-eq-value-Bob" or "and-name-eq-value-Bob" are equivalent
func NewStringCriterionFromString(criterionStr string) (*StringCriterion, error) {
	parts := strings.Split(criterionStr, "-")

	if len(parts) < 5 {
		return nil, fmt.Errorf("invalid criterion string format: expected 5 parts separated by '-', got %d parts", len(parts))
	}

	// Handle values that contain dashes by joining remaining parts
	// Logic, key, operator, and type are case insensitive (convert to uppercase)
	// Value is case sensitive (preserve original case)
	logic := strings.ToUpper(parts[0])
	key := strings.ToLower(parts[1])
	operator := strings.ToLower(parts[2])
	criterionType := strings.ToLower(parts[3])
	value := strings.Join(parts[4:], "-") // Value is case sensitive

	return NewStringCriterionFull(logic, key, operator, criterionType, value)
}

// GetLogic returns the logic of the criterion
func (c StringCriterion) GetLogic() string {
	return c.Logic
}

// GetKey returns the key of the criterion
func (c StringCriterion) GetKey() string {
	return c.Key
}

// GetOperator returns the operator of the criterion
func (c StringCriterion) GetOperator() string {
	return c.Operator
}

// GetType returns the type of the criterion
func (c StringCriterion) GetType() string {
	return c.Type
}

// GetValue returns the value of the criterion
func (c StringCriterion) GetValue() string {
	return c.Value
}

// ToString returns the string representation of the criterion
// The format is: {logic}-{key}-{operator}-{type}-{value}
func (c StringCriterion) ToString() string {
	return c.Logic + "-" + c.Key + "-" + c.Operator + "-" + c.Type + "-" + c.Value
}

// Validate checks if the criterion is valid
func (c StringCriterion) Validate() error {
	if !IsValidCriterionLogic(c.Logic) {
		return fmt.Errorf("invalid criterion logic: %s", c.Logic)
	}
	if c.Key == "" {
		return fmt.Errorf("criterion key cannot be empty")
	}
	if !IsValidCriterionOperator(c.Operator) {
		return fmt.Errorf("invalid criterion operator: %s", c.Operator)
	}
	if !IsValidCriterionType(c.Type) {
		return fmt.Errorf("invalid criterion type: %s", c.Type)
	}
	// Value can be empty for some operators (like bool)
	return nil
}

// GetAvailableCriterionOperators returns a list of all available criterion operators
func GetAvailableCriterionOperators() []string {
	return []string{
		CriterionOpBool,
		CriterionOpEq,
		CriterionOpEqi,
		CriterionOpNe,
		CriterionOpNei,
		CriterionOpLt,
		CriterionOpGt,
		CriterionOpGe,
		CriterionOpLe,
		CriterionOpInc,
		CriterionOpInci,
		CriterionOpNinc,
		CriterionOpNinci,
		CriterionOpRe,
		CriterionOpBegins,
		CriterionOpBeginsi,
		CriterionOpNbegins,
		CriterionOpNbeginsi,
		CriterionOpIn,
		CriterionOpIni,
		CriterionOpNin,
		CriterionOpNini,
	}
}

// GetAvailableCriterionLogic returns a list of all available criterion logic options
func GetAvailableCriterionLogic() []string {
	return []string{
		CriterionLogicIntersection,
		CriterionLogicUnion,
	}
}

// GetAvailableCriterionTypes returns a list of all available criterion types
func GetAvailableCriterionTypes() []string {
	return []string{
		CriterionTypeValue,
		CriterionTypeField,
	}
}

// IsValidCriterionOperator checks if the given operator is valid
func IsValidCriterionOperator(operator string) bool {
	return validCriterionOperators[operator]
}

// IsValidCriterionLogic checks if the given logic is valid
func IsValidCriterionLogic(logic string) bool {
	return validCriterionLogic[logic]
}

// IsValidCriterionType checks if the given type is valid
func IsValidCriterionType(criterionType string) bool {
	return validCriterionTypes[criterionType]
}

func CriteriaToStrings(criteria []Criterion) []string {
	result := make([]string, len(criteria))
	for i, criterion := range criteria {
		result[i] = criterion.ToString()
	}
	return result
}
