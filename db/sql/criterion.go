package sql

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/endor42/common-go/data"
)

const (
	DecimalCast  = "DECIMAL(65,0)"
	StringCast   = "CHAR" // Deprecated: Use getStringCastType(flavor) instead for flavor-aware casting
	DateTimeCast = "DATETIME"
	DateCast     = "DATE"
	TimeCast     = "TIME"
)

// getStringCastType returns the appropriate string cast type based on the database flavor.
// PostgreSQL: Uses TEXT to avoid CHAR(1) truncation issue
// MySQL/BigQuery: Uses CHAR for compatibility
func getStringCastType(flavor string) string {
	switch flavor {
	case FlavorPostgres:
		return "TEXT"
	case FlavorMysql, FlavorBigQuery:
		return "CHAR"
	default:
		return "CHAR"
	}
}

// CriterionToBooleanClause converts a StringCriterion to a SQL WHERE clause.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
//
// For boolean operators (CriterionOpBool), it handles the following:
// - value = true/1/"true"/"1": Returns "field IS NOT NULL AND field IS NOT FALSE"
// - value = false/0/"false"/"0": Returns "field IS NULL OR field IS FALSE"
func CriterionToBooleanClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Handle boolean operator
	return buildBooleanClause(safeFieldName, criterion.Value, getCriterionLogic(criterion))

}

// buildBooleanClause builds a SQL clause for boolean comparisons
// For true values: "field IS NOT NULL AND field IS NOT FALSE"
// For false values: "field IS NULL OR field IS FALSE"
func buildBooleanClause(fieldName string, value string, logic string) (*SqlClause, error) {
	isTruthy := isTruthyValue(value)

	var statement string
	if isTruthy {
		// For true: field IS NOT NULL AND field IS NOT FALSE
		statement = fmt.Sprintf("%s %s IS NOT NULL AND %s IS NOT FALSE", logic, fieldName, fieldName)
	} else {
		// For false: field IS NULL OR field IS FALSE
		statement = fmt.Sprintf("%s (%s IS NULL OR %s IS FALSE)", logic, fieldName, fieldName)
	}

	return &SqlClause{
		Statement:  statement,
		Parameters: make(map[string]string),
	}, nil
}

// isTruthyValue checks if a string value represents a truthy value
// Accepts: "true", "1", "TRUE", "True", etc.
// Returns false for: "false", "0", "FALSE", "False", "", etc.
func isTruthyValue(value string) bool {
	normalized := strings.ToLower(strings.TrimSpace(value))
	return normalized == "true" || normalized == "1"
}

func getCriterionLogic(criterion data.Criterion) string {
	return strings.ToUpper(criterion.GetLogic())
}

// CriterionToDirectClause converts a StringCriterion to a SQL WHERE clause for direct comparison operators.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
//
// Supported operators:
// - eq: Equals (case sensitive) - uses utf8mb4_0900_as_cs collation
// - ne: Not equals (case sensitive) - uses utf8mb4_0900_as_cs collation
// - eqi: Equals (case insensitive) - uses utf8mb4_0900_ai_ci collation
// - nei: Not equals (case insensitive) - uses utf8mb4_0900_ai_ci collation
func CriterionToDirectClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, useCollation bool) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Create the SQL clause
	c := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// Determine operator, collation, and case sensitivity based on criterion operator
	var op string
	var collate string
	var caseSensitive bool

	switch criterion.Operator {
	case data.CriterionOpEq:
		op = "="
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpNe:
		op = "!="
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpEqi:
		op = "="
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	case data.CriterionOpNei:
		op = "!="
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	default:
		return nil, fmt.Errorf("unsupported operator for direct clause: %s", criterion.Operator)
	}

	// Determine the comparand (value or field)
	var comparand string

	if criterion.Type == data.CriterionTypeValue {
		comparand = ":" + placeholder

		// Add static value as a parameter
		c.Parameters[placeholder] = criterion.Value
	} else {
		// Field-to-field comparison
		comparand = GetSafeFieldName(criterion.Value, fieldMap, defaultTable, flavor)
	}

	// Now we need to check if criterion.Value is numeric or string
	// If it's a number, we will need to cast the field to DECIMAL(65,0)
	// If it's a string, we will need to cast as CHAR (or TEXT for PostgreSQL)
	castType := getStringCastType(flavor)
	// Check value type
	if _, err := strconv.Atoi(criterion.Value); err == nil {
		castType = DecimalCast
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Build the SQL statement using the helper function
	c.Statement = buildDirectClause(safeFieldName, comparand, op, castType, collate, getCriterionLogic(criterion), useCollation, caseSensitive)

	return c, nil
}

// CriterionToRelativeClause converts a StringCriterion to a SQL WHERE clause for relative comparisons.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
// The placeholder parameter is used for parameterized queries.
// The castType parameter specifies the SQL cast type (DecimalCast, StringCast, DateCast, DateTimeCast, TimeCast).
//
// Cast Type Behavior:
// - Empty string ("") for value comparisons: Auto-detects type from value (numeric, date, datetime, time, string)
// - Empty string ("") for field-to-field: No casting - trusts database schema (both fields should be compatible types)
// - Explicit cast type: Forces both sides to be cast to the specified type
//
// For relative operators (CriterionOpLt, CriterionOpGt, CriterionOpLe, CriterionOpGe), it handles:
// - Value comparison: field < value (e.g., age < 18) - auto-detects type and casts both sides
// - Field comparison: field < field (e.g., start_date < end_date) - no cast by default, or explicit cast if specified
// - Proper casting: Ensures both sides are cast to the same type for accurate comparison (when castType is provided)
func CriterionToRelativeClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, castType string) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Create the SQL clause
	c := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// Map operator to SQL operator
	var op string
	switch criterion.Operator {
	case data.CriterionOpLt:
		op = "<"
	case data.CriterionOpGt:
		op = ">"
	case data.CriterionOpLe:
		op = "<="
	case data.CriterionOpGe:
		op = ">="
	default:
		return nil, fmt.Errorf("unsupported operator for relative clause: %s", criterion.Operator)
	}

	// Determine the comparand (value or field)
	var comparand string

	if criterion.Type == data.CriterionTypeValue {
		comparand = ":" + placeholder

		// Add static value as a parameter
		c.Parameters[placeholder] = criterion.Value
	} else {
		// Field-to-field comparison
		comparand = GetSafeFieldName(criterion.Value, fieldMap, defaultTable, flavor)
	}

	// Convert criterion.Key into a safe field name using fieldMap
	// Check if the key is a valid aggregate expression first
	var safeFieldName string
	isAggregate := isValidAggregateExpression(criterion.Key)

	if isAggregate {
		// Use aggregate expression as-is (don't quote or qualify)
		safeFieldName = criterion.Key
	} else {
		// Regular field - use safe field name with table qualification
		safeFieldName = GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)
	}

	// Determine the cast type
	// If castType is not provided (empty string), auto-detect it for value comparisons
	if castType == "" {
		if criterion.Type == data.CriterionTypeValue {
			// For value comparisons, detect the type from the value
			castType = detectValueType(criterion.Value, flavor)
		}
		// For field-to-field comparisons, leave castType empty (no casting)
		// This trusts that both fields are of compatible types in the database schema
	}

	// Build the SQL statement
	// For aggregate expressions, don't cast the aggregate itself, only the comparand
	if isAggregate && castType != "" {
		// Special handling for aggregates: don't cast the aggregate, only the comparand
		c.Statement = getCriterionLogic(criterion) + " " + safeFieldName + " " + op + " CAST(" + comparand + " AS " + castType + ")"
	} else {
		// Regular field or no casting needed
		c.Statement = buildRelativeClause(safeFieldName, comparand, op, castType, getCriterionLogic(criterion))
	}

	return c, nil
}

// buildDirectClause builds a SQL clause for direct comparison operators (eq, ne, eqi, nei)
// It handles three modes:
// 1. With collation: Uses MySQL COLLATE for case sensitivity
// 2. Without collation, case sensitive: Uses CAST for type consistency
// 3. Without collation, case insensitive: Uses LOWER(CAST(...)) for strings, CAST for numbers
func buildDirectClause(fieldName string, comparand string, op string, castType string, collate string, logic string, useCollation bool, caseSensitive bool) string {
	if useCollation {
		// Mode 1: Use MySQL collation
		return logic +
			" " + fieldName + " " + op + " " +
			" CAST(" + comparand + " AS " + castType + ")" +
			" COLLATE " + collate
	}

	// Mode 2 & 3: Without collation
	if caseSensitive {
		// Mode 2: Case sensitive - just use CAST
		return logic +
			" CAST(" + fieldName + " AS " + castType + ") " + op + " " +
			" CAST(" + comparand + " AS " + castType + ")"
	}

	// Mode 3: Case insensitive - use LOWER for strings, CAST for numbers
	switch castType {
	case DecimalCast:
		// Numbers are case-insensitive by nature, just use CAST
		return logic +
			" CAST(" + fieldName + " AS " + castType + ") " + op + " " +
			" CAST(" + comparand + " AS " + castType + ")"
	case StringCast:
		// Strings need LOWER for case-insensitive comparison
		return logic +
			" LOWER(CAST(" + fieldName + " AS " + castType + " )) " + op + " " +
			" LOWER(CAST(" + comparand + " AS " + castType + "))"
	default:
		// Fallback to case-sensitive CAST
		return logic +
			" CAST(" + fieldName + " AS " + castType + ") " + op + " " +
			" CAST(" + comparand + " AS " + castType + ")"
	}
}

// buildRelativeClause builds a SQL clause for relative comparison operators (lt, gt, le, ge)
// If castType is empty, it performs a direct comparison without casting (trusts database schema)
// If castType is provided, it casts both sides to the same type for accurate comparison
// Examples:
//   - With cast: AND CAST(`users`.`age` AS DECIMAL(65,0)) > CAST(:age_val AS DECIMAL(65,0))
//   - No cast:   AND `events`.`start_date` < `events`.`end_date`
func buildRelativeClause(fieldName string, comparand string, op string, castType string, logic string) string {
	if castType == "" {
		// No casting - direct comparison (for field-to-field when types match)
		return logic + " " + fieldName + " " + op + " " + comparand
	}

	// With casting - ensures both sides are compared as the same type
	return logic +
		" CAST(" + fieldName + " AS " + castType + ") " + op +
		" CAST(" + comparand + " AS " + castType + ")"
}

// buildContainsClause builds a SQL clause for contains/includes operators (inc, inci, ninc, ninci)
// It handles three modes similar to buildDirectClause:
// 1. With collation: Uses MySQL COLLATE for case sensitivity with LIKE and CONCAT for wildcards
// 2. Without collation, case sensitive: Uses CAST with LIKE and CONCAT for wildcards
// 3. Without collation, case insensitive: Uses LOWER(CAST(...)) with LIKE and CONCAT for wildcards
func buildContainsClause(fieldName string, comparand string, op string, castType string, collate string, logic string, useCollation bool, caseSensitive bool) string {
	if useCollation {
		// Mode 1: Use MySQL collation with LIKE
		// CONCAT adds wildcards around the casted comparand
		return logic +
			" " + fieldName + " " + op + " " +
			" CONCAT('%', CAST(" + comparand + " AS " + castType + "), '%')" +
			" COLLATE " + collate
	}

	// Mode 2 & 3: Without collation
	if caseSensitive {
		// Mode 2: Case sensitive - use CAST with LIKE
		// CONCAT adds wildcards around the casted comparand
		return logic +
			" CAST(" + fieldName + " AS " + castType + ") " + op + " " +
			" CONCAT('%', CAST(" + comparand + " AS " + castType + "), '%')"
	}

	// Mode 3: Case insensitive - use LOWER(CAST(...)) with LIKE
	// CONCAT adds wildcards, and LOWER makes it case-insensitive
	return logic +
		" LOWER(CAST(" + fieldName + " AS " + castType + ")) " + op + " " +
		" LOWER(CONCAT('%', CAST(" + comparand + " AS " + castType + "), '%'))"
}

// buildBeginsClause builds a SQL clause for begins-with operators (begins, beginsi, nbegins, nbeginsi)
// It handles three modes similar to buildContainsClause:
// 1. With collation: Uses MySQL COLLATE for case sensitivity with LIKE and CONCAT for trailing wildcard
// 2. Without collation, case sensitive: Uses CAST with LIKE and CONCAT for trailing wildcard
// 3. Without collation, case insensitive: Uses LOWER(CAST(...)) with LIKE and CONCAT for trailing wildcard
func buildBeginsClause(fieldName string, comparand string, op string, castType string, collate string, logic string, useCollation bool, caseSensitive bool) string {
	if useCollation {
		// Mode 1: Use MySQL collation with LIKE
		// CONCAT adds trailing wildcard to the casted comparand
		return logic +
			" " + fieldName + " " + op + " " +
			" CONCAT(CAST(" + comparand + " AS " + castType + "), '%')" +
			" COLLATE " + collate
	}

	// Mode 2 & 3: Without collation
	if caseSensitive {
		// Mode 2: Case sensitive - use CAST with LIKE
		// CONCAT adds trailing wildcard to the casted comparand
		return logic +
			" CAST(" + fieldName + " AS " + castType + ") " + op + " " +
			" CONCAT(CAST(" + comparand + " AS " + castType + "), '%')"
	}

	// Mode 3: Case insensitive - use LOWER(CAST(...)) with LIKE
	// CONCAT adds trailing wildcard, and LOWER makes it case-insensitive
	return logic +
		" LOWER(CAST(" + fieldName + " AS " + castType + ")) " + op + " " +
		" LOWER(CONCAT(CAST(" + comparand + " AS " + castType + "), '%'))"
}

// CriterionToContainsClause converts a StringCriterion to a SQL WHERE clause for contains/includes operators.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
// The placeholder parameter is used for parameterized queries.
// The useCollation parameter determines whether to use MySQL COLLATE for case sensitivity.
//
// Supported operators:
// - inc: Includes/contains (case sensitive) - uses LIKE '%value%' with utf8mb4_0900_as_cs collation
// - inci: Includes/contains (case insensitive) - uses LIKE '%value%' with utf8mb4_0900_ai_ci collation
// - ninc: Not includes/contains (case sensitive) - uses NOT LIKE '%value%' with utf8mb4_0900_as_cs collation
// - ninci: Not includes/contains (case insensitive) - uses NOT LIKE '%value%' with utf8mb4_0900_ai_ci collation
func CriterionToContainsClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, useCollation bool) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Create the SQL clause
	c := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// Determine operator, collation, and case sensitivity based on criterion operator
	var op string
	var collate string
	var caseSensitive bool

	switch criterion.Operator {
	case data.CriterionOpInc:
		op = "LIKE"
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpInci:
		op = "LIKE"
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	case data.CriterionOpNinc:
		op = "NOT LIKE"
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpNinci:
		op = "NOT LIKE"
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	default:
		return nil, fmt.Errorf("unsupported operator for contains clause: %s", criterion.Operator)
	}

	// Determine the comparand (value or field)
	var comparand string

	if criterion.Type == data.CriterionTypeValue {
		// Value comparison: use placeholder
		comparand = ":" + placeholder
		// Add the value as a parameter (without wildcards - they'll be added in SQL via CONCAT)
		c.Parameters[placeholder] = criterion.Value
	} else {
		// Field-to-field comparison: use the field name directly
		comparand = GetSafeFieldName(criterion.Value, fieldMap, defaultTable, flavor)
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Build the SQL statement using the helper function
	c.Statement = buildContainsClause(safeFieldName, comparand, op, getStringCastType(flavor), collate, getCriterionLogic(criterion), useCollation, caseSensitive)

	return c, nil
}

// CriterionToBeginsClause converts a StringCriterion to a SQL WHERE clause for begins-with operators.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
// The placeholder parameter is used for parameterized queries.
// The useCollation parameter determines whether to use MySQL COLLATE for case sensitivity.
//
// Supported operators:
// - begins: Begins with (case sensitive) - uses LIKE 'value%' with utf8mb4_0900_as_cs collation
// - beginsi: Begins with (case insensitive) - uses LIKE 'value%' with utf8mb4_0900_ai_ci collation
// - nbegins: Not begins with (case sensitive) - uses NOT LIKE 'value%' with utf8mb4_0900_as_cs collation
// - nbeginsi: Not begins with (case insensitive) - uses NOT LIKE 'value%' with utf8mb4_0900_ai_ci collation
func CriterionToBeginsClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, useCollation bool) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Create the SQL clause
	c := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// Determine operator, collation, and case sensitivity based on criterion operator
	var op string
	var collate string
	var caseSensitive bool

	switch criterion.Operator {
	case data.CriterionOpBegins:
		op = "LIKE"
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpBeginsi:
		op = "LIKE"
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	case data.CriterionOpNbegins:
		op = "NOT LIKE"
		collate = "utf8mb4_0900_as_cs"
		caseSensitive = true
	case data.CriterionOpNbeginsi:
		op = "NOT LIKE"
		collate = "utf8mb4_0900_ai_ci"
		caseSensitive = false
	default:
		return nil, fmt.Errorf("unsupported operator for begins clause: %s", criterion.Operator)
	}

	// Determine the comparand (value or field)
	var comparand string

	if criterion.Type == data.CriterionTypeValue {
		// Value comparison: use placeholder
		comparand = ":" + placeholder
		// Add the value as a parameter (without wildcards - they'll be added in SQL via CONCAT)
		c.Parameters[placeholder] = criterion.Value
	} else {
		// Field-to-field comparison: use the field name directly
		comparand = GetSafeFieldName(criterion.Value, fieldMap, defaultTable, flavor)
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Build the SQL statement using the helper function
	c.Statement = buildBeginsClause(safeFieldName, comparand, op, getStringCastType(flavor), collate, getCriterionLogic(criterion), useCollation, caseSensitive)

	return c, nil
}

// buildRegexClause builds a SQL clause for regular expression operators
// It handles different SQL flavors and ensures proper type casting:
// 1. MySQL: Uses REGEXP operator with CAST to ensure string type
// 2. PostgreSQL: Uses ~ operator with CAST to ensure string type
// 3. BigQuery: Uses REGEXP_CONTAINS function with CAST to ensure string type
func buildRegexClause(fieldName string, comparand string, castType string, logic string, flavor string) string {
	switch flavor {
	case FlavorPostgres:
		// PostgreSQL uses ~ for regex matching
		// Cast both field and pattern to string type
		return logic + " CAST(" + fieldName + " AS " + castType + ") ~ CAST(" + comparand + " AS " + castType + ")"
	case FlavorBigQuery:
		// BigQuery uses REGEXP_CONTAINS function
		// Cast both field and pattern to string type
		return logic + " REGEXP_CONTAINS(CAST(" + fieldName + " AS " + castType + "), CAST(" + comparand + " AS " + castType + "))"
	default:
		// MySQL (and default) uses REGEXP operator
		// Cast both field and pattern to string type
		return logic + " CAST(" + fieldName + " AS " + castType + ") REGEXP CAST(" + comparand + " AS " + castType + ")"
	}
}

// CriterionToRegexClause converts a StringCriterion to a SQL WHERE clause for regular expression matching.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
// The placeholder parameter is used for parameterized queries.
//
// Supported operators:
// - re: Regular expression match
//
// SQL operators by flavor:
// - MySQL: REGEXP operator (e.g., `email REGEXP '^[a-z]+@example\.com$'`)
// - PostgreSQL: ~ operator (e.g., `email ~ '^[a-z]+@example\.com$'`)
// - BigQuery: REGEXP_CONTAINS function (e.g., `REGEXP_CONTAINS(email, r'^[a-z]+@example\.com$')`)
//
// Note: Regular expressions are case-sensitive by default in all flavors.
// For case-insensitive matching, use appropriate regex flags in the pattern itself:
// - MySQL: No built-in flag, use character classes like [aA]
// - PostgreSQL: Use ~* operator (not currently supported, use (?i) flag in pattern)
// - BigQuery: Use (?i) flag in the pattern
func CriterionToRegexClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	c := &SqlClause{
		Parameters: make(map[string]string),
	}

	// Validate operator
	if criterion.Operator != data.CriterionOpRe {
		return nil, fmt.Errorf("unsupported operator for regex clause: %s", criterion.Operator)
	}

	// Determine the comparand (value or field)
	var comparand string

	if criterion.Type == data.CriterionTypeValue {
		// Value comparison: use placeholder
		comparand = ":" + placeholder
		// Add the regex pattern as a parameter
		c.Parameters[placeholder] = criterion.Value
	} else {
		// Field-to-field comparison: use the field name directly
		comparand = GetSafeFieldName(criterion.Value, fieldMap, defaultTable, flavor)
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Build the SQL clause using the helper function
	// Regex operations always work on strings, so we use flavor-aware string cast
	c.Statement = buildRegexClause(safeFieldName, comparand, getStringCastType(flavor), getCriterionLogic(criterion), flavor)

	return c, nil
}

// detectValueType determines the appropriate SQL cast type for a given value
// It detects:
// - Numeric values (integers, decimals) -> DecimalCast
// - DateTime values (YYYY-MM-DD HH:MM:SS, with optional microseconds) -> DateTimeCast
// - Date values (YYYY-MM-DD) -> DateCast
// - Time values (HH:MM:SS, with optional microseconds) -> TimeCast
// - Everything else -> flavor-aware string cast (TEXT for PostgreSQL, CHAR for MySQL/BigQuery)
func detectValueType(value string, flavor string) string {
	// Trim whitespace
	value = strings.TrimSpace(value)

	// Check if it's a number (integer or decimal)
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return DecimalCast
	}

	// Check for DATETIME format: YYYY-MM-DD HH:MM:SS or YYYY-MM-DD HH:MM:SS.microseconds
	// Examples: "2024-01-15 14:30:00", "2024-01-15 14:30:00.123456"
	datetimePattern := `^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}(\.\d+)?$`
	if matched, _ := regexp.MatchString(datetimePattern, value); matched {
		return DateTimeCast
	}

	// Check for DATE format: YYYY-MM-DD
	// Example: "2024-01-15"
	datePattern := `^\d{4}-\d{2}-\d{2}$`
	if matched, _ := regexp.MatchString(datePattern, value); matched {
		return DateCast
	}

	// Check for TIME format: HH:MM:SS or HH:MM:SS.microseconds
	// Examples: "14:30:00", "14:30:00.123456"
	timePattern := `^\d{2}:\d{2}:\d{2}(\.\d+)?$`
	if matched, _ := regexp.MatchString(timePattern, value); matched {
		return TimeCast
	}

	// Default to flavor-aware string cast
	return getStringCastType(flavor)
}

// CriterionToInClause converts a StringCriterion to a SQL WHERE clause for IN operators.
// The fieldMap parameter maps field names to table names.
// The defaultTable parameter is used when a field is not found in the fieldMap.
// The flavor parameter determines the SQL dialect (mysql, postgres, bigquery).
// The placeholder parameter is used as a base for parameterized queries (e.g., "status" becomes "status_0", "status_1", etc.).
//
// Supported operators:
// - in: IN list (case sensitive) - uses IN (:val_0, :val_1, ...)
// - ini: IN list (case insensitive) - uses LOWER(CAST(...)) IN (LOWER(CAST(:val_0 AS CHAR)), ...)
// - nin: NOT IN list (case sensitive) - uses NOT IN (:val_0, :val_1, ...)
// - nini: NOT IN list (case insensitive) - uses LOWER(CAST(...)) NOT IN (LOWER(CAST(:val_0 AS CHAR)), ...)
//
// The criterion.Value should contain comma-delimited values: "Red,Blue,Green"
// For value type: Creates numbered placeholders and adds them to parameters
// For field type: Converts field names to safe field names (no parameters)
func CriterionToInClause(criterion *data.StringCriterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Create the SQL clause
	c := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// Determine operator and case sensitivity based on criterion operator
	var op string
	var caseSensitive bool

	switch criterion.Operator {
	case data.CriterionOpIn:
		op = "IN"
		caseSensitive = true
	case data.CriterionOpIni:
		op = "IN"
		caseSensitive = false
	case data.CriterionOpNin:
		op = "NOT IN"
		caseSensitive = true
	case data.CriterionOpNini:
		op = "NOT IN"
		caseSensitive = false
	default:
		return nil, fmt.Errorf("unsupported operator for IN clause: %s", criterion.Operator)
	}

	// Parse comma-delimited values
	values := strings.Split(criterion.Value, ",")
	if len(values) == 0 {
		return nil, fmt.Errorf("IN clause requires at least one value")
	}

	// Trim whitespace from each value
	for i := range values {
		values[i] = strings.TrimSpace(values[i])
	}

	// Convert criterion.Key into a safe field name using fieldMap
	safeFieldName := GetSafeFieldName(criterion.Key, fieldMap, defaultTable, flavor)

	// Build the IN clause based on type (value or field)
	if criterion.Type == data.CriterionTypeValue {
		// Value type: Create numbered placeholders
		c.Statement = buildInClauseWithValues(safeFieldName, values, op, getStringCastType(flavor), getCriterionLogic(criterion), placeholder, caseSensitive, c.Parameters)
	} else {
		// Field type: Convert field names to safe field names
		c.Statement = buildInClauseWithFields(safeFieldName, values, op, getStringCastType(flavor), getCriterionLogic(criterion), fieldMap, defaultTable, flavor, caseSensitive)
	}

	return c, nil
}

// buildInClauseWithValues builds an IN clause for value comparisons with numbered placeholders
// For case sensitive: AND `table`.`field` IN (:placeholder_0, :placeholder_1, :placeholder_2)
// For case insensitive: AND LOWER(CAST(`table`.`field` AS CHAR)) IN (LOWER(CAST(:placeholder_0 AS CHAR)), LOWER(CAST(:placeholder_1 AS CHAR)), ...)
// It also populates the parameters map with numbered placeholders
func buildInClauseWithValues(fieldName string, values []string, op string, castType string, logic string, placeholder string, caseSensitive bool, parameters map[string]string) string {
	// Build the list of placeholders
	placeholders := make([]string, len(values))

	for i, value := range values {
		// Create numbered placeholder: placeholder_0, placeholder_1, etc.
		numberedPlaceholder := fmt.Sprintf("%s_%d", placeholder, i)

		// Add to parameters map
		parameters[numberedPlaceholder] = value

		// Build the placeholder reference for SQL
		if caseSensitive {
			// Case sensitive: CAST(:placeholder_i AS CHAR)
			placeholders[i] = "CAST(:" + numberedPlaceholder + " AS " + castType + ")"
		} else {
			// Case insensitive: LOWER(CAST(:placeholder_i AS CHAR))
			placeholders[i] = "LOWER(CAST(:" + numberedPlaceholder + " AS " + castType + "))"
		}
	}

	// Join placeholders with commas
	placeholderList := strings.Join(placeholders, ", ")

	// Build the final SQL statement
	if caseSensitive {
		// Case sensitive: CAST(field AS CHAR) IN (...)
		return logic + " CAST(" + fieldName + " AS " + castType + ") " + op + " (" + placeholderList + ")"
	}

	// Case insensitive: LOWER(CAST(field AS CHAR)) IN (...)
	return logic + " LOWER(CAST(" + fieldName + " AS " + castType + ")) " + op + " (" + placeholderList + ")"
}

// buildInClauseWithFields builds an IN clause for field-to-field comparisons
// For case sensitive: AND `table`.`field` IN (`table`.`field1`, `table`.`field2`, `table`.`field3`)
// For case insensitive: AND LOWER(CAST(`table`.`field` AS CHAR)) IN (LOWER(CAST(`table`.`field1` AS CHAR)), LOWER(CAST(`table`.`field2` AS CHAR)), ...)
func buildInClauseWithFields(fieldName string, fieldNames []string, op string, castType string, logic string, fieldMap map[string]string, defaultTable string, flavor string, caseSensitive bool) string {
	// Build the list of safe field names
	safeFields := make([]string, len(fieldNames))

	for i, field := range fieldNames {
		// Convert each field name to a safe field name
		safeField := GetSafeFieldName(field, fieldMap, defaultTable, flavor)

		if caseSensitive {
			// Case sensitive: CAST(field AS CHAR)
			safeFields[i] = "CAST(" + safeField + " AS " + castType + ")"
		} else {
			// Case insensitive: LOWER(CAST(field AS CHAR))
			safeFields[i] = "LOWER(CAST(" + safeField + " AS " + castType + "))"
		}
	}

	// Join field names with commas
	fieldList := strings.Join(safeFields, ", ")

	// Build the final SQL statement
	if caseSensitive {
		// Case sensitive: CAST(field AS CHAR) IN (...)
		return logic + " CAST(" + fieldName + " AS " + castType + ") " + op + " (" + fieldList + ")"
	}

	// Case insensitive: LOWER(CAST(field AS CHAR)) IN (...)
	return logic + " LOWER(CAST(" + fieldName + " AS " + castType + ")) " + op + " (" + fieldList + ")"
}

// CriterionToSqlClause converts a Criterion to a SQL WHERE clause by dispatching to the appropriate
// specialized function based on the operator.
//
// Parameters:
//   - criterion: The criterion to convert (must be *data.StringCriterion)
//   - fieldMap: Maps field names to table names
//   - defaultTable: Used when a field is not found in the fieldMap
//   - flavor: SQL dialect (mysql, postgres, bigquery)
//   - placeholder: Base name for parameterized queries (e.g., "status" becomes "status_0", "status_1", etc.)
//   - useCollation: Whether to use MySQL COLLATE for case sensitivity (for contains/begins operators)
//   - castType: Optional explicit cast type for relative operators (empty string for auto-detection)
//
// Operator routing:
//   - bool: CriterionToBooleanClause
//   - eq, eqi, ne, nei: CriterionToDirectClause
//   - lt, gt, le, ge: CriterionToRelativeClause
//   - inc, inci, ninc, ninci: CriterionToContainsClause
//   - begins, beginsi, nbegins, nbeginsi: CriterionToBeginsClause
//   - re: CriterionToRegexClause
//   - in, ini, nin, nini: CriterionToInClause
//
// Returns:
//   - *SqlClause: Contains the SQL statement and parameters map
//   - error: If the criterion is invalid or operator is unsupported
func CriterionToSqlClause(criterion data.Criterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, useCollation bool, castType string) (*SqlClause, error) {
	if criterion == nil {
		return nil, fmt.Errorf("criterion cannot be nil")
	}

	// Convert to StringCriterion (the only concrete implementation we support)
	stringCriterion, ok := criterion.(*data.StringCriterion)
	if !ok {
		return nil, fmt.Errorf("criterion must be *data.StringCriterion, got %T", criterion)
	}

	// Route to the appropriate function based on operator
	operator := stringCriterion.GetOperator()

	switch operator {
	case data.CriterionOpBool:
		return CriterionToBooleanClause(stringCriterion, fieldMap, defaultTable, flavor)

	case data.CriterionOpEq, data.CriterionOpEqi, data.CriterionOpNe, data.CriterionOpNei:
		return CriterionToDirectClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder, useCollation)

	case data.CriterionOpLt, data.CriterionOpGt, data.CriterionOpLe, data.CriterionOpGe:
		return CriterionToRelativeClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder, castType)

	case data.CriterionOpInc, data.CriterionOpInci, data.CriterionOpNinc, data.CriterionOpNinci:
		return CriterionToContainsClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder, useCollation)

	case data.CriterionOpBegins, data.CriterionOpBeginsi, data.CriterionOpNbegins, data.CriterionOpNbeginsi:
		return CriterionToBeginsClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder, useCollation)

	case data.CriterionOpRe:
		return CriterionToRegexClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder)

	case data.CriterionOpIn, data.CriterionOpIni, data.CriterionOpNin, data.CriterionOpNini:
		return CriterionToInClause(stringCriterion, fieldMap, defaultTable, flavor, placeholder)

	default:
		return nil, fmt.Errorf("unsupported operator: %s", operator)
	}
}
