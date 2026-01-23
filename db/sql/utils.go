package sql

import (
	"regexp"
	"strings"
)

// GetSafeFieldName converts a field name to a safe, quoted SQL field name using the field map.
// If the field is in the fieldMap, it uses the mapped table name.
// Otherwise, it uses the default table name.
// The flavor parameter determines the quoting style (mysql, postgres, bigquery).
func GetSafeFieldName(field string, fieldMap map[string]string, defaultTable string, flavor string) string {
	// If field is in fieldMap, we will use the mapped name
	if tableName, ok := fieldMap[field]; ok {
		// Now that we know that field is in fieldMap, we can use the mapped name
		if tableName != "having" {
			// Extract the actual field name (last part after the last dot)
			actualField := field
			if idx := strings.LastIndex(field, "."); idx >= 0 {
				actualField = field[idx+1:]
			}
			return TabledFieldName(actualField, tableName, flavor)
		}
	}

	// Extract the actual field name (last part after the last dot)
	actualField := field
	if idx := strings.LastIndex(field, "."); idx >= 0 {
		actualField = field[idx+1:]
	}
	return TabledFieldName(actualField, defaultTable, flavor)
}

// TabledFieldName creates a fully qualified field name with table prefix.
// The flavor parameter determines the quoting style (mysql, postgres, bigquery).
func TabledFieldName(field string, tableName string, flavor string) string {
	return Quote(Escape(tableName), flavor) + "." + Quote(Escape(field), flavor)
}

// Escape a SQL string for safe use in queries
func Escape(name string) string {
	name = strings.ReplaceAll(name, "\\", "\\\\")
	name = strings.ReplaceAll(name, `\0`, "\\0")
	name = strings.ReplaceAll(name, "\n", "\\n")
	name = strings.ReplaceAll(name, "\r", "\\r")
	name = strings.ReplaceAll(name, "'", "\\'")
	name = strings.ReplaceAll(name, `"`, `\\"`)
	name = strings.ReplaceAll(name, "x1a", "\\Z")

	return name
}

// Quote SQL string based on the database flavor
func Quote(name string, flavor string) string {
	var quoteChar string

	// Determine quote character based on flavor
	switch flavor {
	case FlavorPostgres:
		quoteChar = `"`
	case FlavorMysql, FlavorBigQuery:
		quoteChar = "`"
	default:
		quoteChar = "`"
	}

	// Remove existing quote characters and wrap with appropriate quotes
	name = strings.ReplaceAll(name, quoteChar, "")
	name = quoteChar + name + quoteChar

	num := strings.Count(name, ".")

	if num > 1 {
		// this is specific to BigQuery table names (project.dataset.table)
		// we may need to find better solution for this
		return name
	} else {
		idx := strings.LastIndex(name, ".")
		if idx > 0 {
			name = name[:idx] + quoteChar + "." + quoteChar + name[idx+1:]
		}
	}

	return name
}

// ConvertParamsToInterface converts a map[string]string to map[string]interface{}.
// This is useful for sqlx.BindNamed() which requires map[string]interface{} instead of map[string]string.
//
// Example:
//
//	params := q.Parameters // map[string]string from QueryBuilder
//	paramsInterface := sql.ConvertParamsToInterface(params)
//	query, args, err := db.BindNamed(sqlQuery, paramsInterface)
func ConvertParamsToInterface(params map[string]string) map[string]interface{} {
	if params == nil {
		return nil
	}

	result := make(map[string]interface{}, len(params))
	for k, v := range params {
		result[k] = v
	}
	return result
}

// Supported aggregate functions (whitelist for security)
var supportedAggregateFunctions = []string{
	"COUNT",
	"AVG",
	"SUM",
	"MAX",
	"MIN",
}

// isValidAggregateExpression checks if an expression is a valid aggregate function call.
// It validates that:
// 1. The expression matches the pattern: FUNCTION(field) or FUNCTION(*)
// 2. The function is in the whitelist of supported aggregate functions
// 3. The field name (if not *) contains only valid characters
//
// Examples:
//   - "COUNT(customer_id)" → true
//   - "COUNT(*)" → true
//   - "AVG(assets)" → true
//   - "COUNT(table.field)" → true (qualified field names allowed)
//   - "INVALID(field)" → false
//   - "COUNT(customer_id); DROP TABLE" → false
func isValidAggregateExpression(expr string) bool {
	// Trim whitespace
	expr = strings.TrimSpace(expr)

	// Check if expression contains parentheses
	if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
		return false
	}

	// Extract function name and argument
	openParen := strings.Index(expr, "(")
	closeParen := strings.LastIndex(expr, ")")

	if openParen == -1 || closeParen == -1 || closeParen <= openParen {
		return false
	}

	functionName := strings.ToUpper(strings.TrimSpace(expr[:openParen]))
	argument := strings.TrimSpace(expr[openParen+1 : closeParen])

	// Check if there's anything after the closing parenthesis (potential SQL injection)
	if closeParen < len(expr)-1 {
		remainder := strings.TrimSpace(expr[closeParen+1:])
		if remainder != "" {
			return false
		}
	}

	// Validate function name is in whitelist
	isValidFunction := false
	for _, validFunc := range supportedAggregateFunctions {
		if functionName == validFunc {
			isValidFunction = true
			break
		}
	}

	if !isValidFunction {
		return false
	}

	// Allow "*" for COUNT(*)
	if argument == "*" {
		return functionName == "COUNT"
	}

	// Validate field name contains only alphanumeric, underscore, dot (for table.field)
	// This prevents SQL injection
	validFieldPattern := regexp.MustCompile(`^[a-zA-Z0-9_\.]+$`)
	return validFieldPattern.MatchString(argument)
}
