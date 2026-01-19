package sql

import "strings"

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
