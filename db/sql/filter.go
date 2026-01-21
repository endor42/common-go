package sql

import (
	"fmt"

	"github.com/endor42/common-go/data"
	"go.uber.org/zap"
)

// filterCategory represents a filter with its original index preserved
type filterCategory struct {
	filter *data.Filter
	index  int // Original index in the filters array
}

// buildPlaceholder creates a unique placeholder name for a criterion parameter.
// The placeholder follows the pattern: filter_{filterIndex}_criterion_{criterionIndex}_{key}
//
// This ensures that parameters are uniquely named even when multiple filters
// or criteria use the same field name.
//
// Parameters:
//   - filterIndex: The index of the filter in the filters array (0-based)
//   - criterionIndex: The index of the criterion within the filter (0-based)
//   - key: The field name from the criterion
//
// Returns:
//   - A unique placeholder string
//
// Example:
//   - buildPlaceholder(0, 0, "status") → "filter_0_criterion_0_status"
//   - buildPlaceholder(1, 2, "price") → "filter_1_criterion_2_price"
func buildPlaceholder(filterIndex, criterionIndex int, key string) string {
	return fmt.Sprintf("filter_%d_criterion_%d_%s", filterIndex, criterionIndex, key)
}

// splitFilters separates filters into WHERE filters and HAVING filters.
//
// A filter is categorized as a HAVING filter if ANY of its criteria has Key = "having".
// Otherwise, it's a WHERE filter.
//
// The function preserves the original filter indices so that placeholder names
// remain consistent regardless of the split.
//
// Parameters:
//   - filters: Array of filters to split
//
// Returns:
//   - whereFilters: Filters that should go in the WHERE clause (with original indices)
//   - havingFilters: Filters that should go in the HAVING clause (with original indices)
//
// Example:
//
//	filters := []*data.Filter{
//	    {Criteria: []Criterion{NewStringCriterion("status", "eq", "active")}},      // Index 0 → WHERE
//	    {Criteria: []Criterion{NewStringCriterion("having", "gt", "5")}},           // Index 1 → HAVING
//	    {Criteria: []Criterion{NewStringCriterion("price", "lt", "100")}},          // Index 2 → WHERE
//	}
//	whereFilters, havingFilters := splitFilters(filters)
//	// whereFilters: [{filter: filters[0], index: 0}, {filter: filters[2], index: 2}]
//	// havingFilters: [{filter: filters[1], index: 1}]
func splitFilters(filters []*data.Filter) (whereFilters, havingFilters []filterCategory) {
	whereFilters = make([]filterCategory, 0)
	havingFilters = make([]filterCategory, 0)

	for i, filter := range filters {
		if filter == nil {
			continue
		}

		// Check if any criterion in this filter is a HAVING criterion
		isHavingFilter := false
		for _, criterion := range filter.Criteria {
			if criterion != nil && isHavingCriterion(criterion) {
				isHavingFilter = true
				break
			}
		}

		// Categorize the filter
		category := filterCategory{
			filter: filter,
			index:  i,
		}

		if isHavingFilter {
			havingFilters = append(havingFilters, category)
		} else {
			whereFilters = append(whereFilters, category)
		}
	}

	return whereFilters, havingFilters
}

// isHavingCriterion determines if a criterion should be in the HAVING clause.
// A criterion is a HAVING criterion if:
// 1. Its key is exactly "having" (legacy support), OR
// 2. Its key is a valid aggregate expression (e.g., "COUNT(customer_id)")
func isHavingCriterion(criterion data.Criterion) bool {
	key := criterion.GetKey()

	// Legacy support: key = "having"
	if key == "having" {
		return true
	}

	// Check if key is a valid aggregate expression
	return isValidAggregateExpression(key)
}

// buildFilterClause processes a single filter and converts all its criteria to SQL.
//
// This function iterates through all criteria in the filter and:
// 1. Calls CriterionToSqlClause for each criterion
// 2. Combines the SQL statements using the criterion's logic (AND/OR)
// 3. Collects all parameters from all criteria
// 4. Wraps the result in parentheses if there are multiple criteria
//
// Parameters:
//   - filter: The filter to process
//   - filterIndex: The original index of this filter (for placeholder naming)
//   - fieldMap: Maps field names to table names
//   - defaultTable: Used when a field is not found in the fieldMap
//   - flavor: SQL dialect (mysql, postgres, bigquery)
//   - useCollation: Whether to use MySQL COLLATE for case sensitivity
//   - castType: Optional explicit cast type for relative operators
//
// Returns:
//   - *SqlClause: Contains the SQL statement and parameters map
//   - error: If any criterion conversion fails
//
// Example:
//
//	filter := &data.Filter{
//	    Logic: "AND",
//	    Criteria: []Criterion{
//	        NewStringCriterion("status", "eq", "active"),      // Logic: AND
//	        NewStringCriterionOr("role", "eq", "admin"),       // Logic: OR
//	    },
//	}
//	result, _ := buildFilterClause(filter, 0, fieldMap, "users", "mysql", false, "")
//	// Result.Statement: "(`users`.`status` = :filter_0_criterion_0_status OR `users`.`role` = :filter_0_criterion_1_role)"
//	// Result.Parameters: {"filter_0_criterion_0_status": "active", "filter_0_criterion_1_role": "admin"}
func buildFilterClause(filter *data.Filter, filterIndex int, fieldMap map[string]string, defaultTable string, flavor string, useCollation bool, castType string) (*SqlClause, error) {
	if filter == nil {
		return nil, fmt.Errorf("filter cannot be nil")
	}

	// Initialize result
	result := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// If no criteria, return empty clause
	if len(filter.Criteria) == 0 {
		return result, nil
	}

	// Process each criterion
	statements := make([]string, 0, len(filter.Criteria))
	for i, criterion := range filter.Criteria {
		if criterion == nil {
			continue
		}

		// Build placeholder for this criterion
		placeholder := buildPlaceholder(filterIndex, i, criterion.GetKey())

		// Convert criterion to SQL
		clause, err := CriterionToSqlClause(criterion, fieldMap, defaultTable, flavor, placeholder, useCollation, castType)
		if err != nil {
			return nil, fmt.Errorf("failed to convert criterion at index %d: %w", i, err)
		}

		// Add the statement (without the leading logic operator)
		// We'll add the logic operators between statements later
		statements = append(statements, clause.Statement)

		// Merge parameters
		for key, value := range clause.Parameters {
			result.Parameters[key] = value
		}
	}

	// If no statements were generated, return empty clause
	if len(statements) == 0 {
		return result, nil
	}

	// Combine statements
	// The logic operator is at the BEGINNING of each statement (e.g., "AND field = value")
	// We need to remove the first logic operator and join the rest
	combined := ""
	for i, stmt := range statements {
		if i == 0 {
			// First statement: remove the leading logic operator (AND/OR)
			combined = trimLeadingLogic(stmt)
		} else {
			// Subsequent statements: keep the logic operator
			combined += " " + stmt
		}
	}

	// Wrap in parentheses if there are multiple criteria
	if len(statements) > 1 {
		result.Statement = "(" + combined + ")"
	} else {
		result.Statement = combined
	}

	return result, nil
}

// trimLeadingLogic removes the leading "AND " or "OR " from a SQL statement.
//
// This is used when processing the first criterion in a filter, where we don't
// want the leading logic operator.
//
// Parameters:
//   - stmt: The SQL statement to trim
//
// Returns:
//   - The statement without the leading logic operator
//
// Example:
//   - trimLeadingLogic("AND `users`.`status` = :status") → "`users`.`status` = :status"
//   - trimLeadingLogic("OR `users`.`role` = :role") → "`users`.`role` = :role"
func trimLeadingLogic(stmt string) string {
	if len(stmt) >= 4 && stmt[:4] == "AND " {
		return stmt[4:]
	}
	if len(stmt) >= 3 && stmt[:3] == "OR " {
		return stmt[3:]
	}
	return stmt
}

// combineFilterClauses combines multiple filter clauses using the filter's logic operator.
//
// This function takes an array of filterCategory (filters with their original indices)
// and combines them into a single SQL clause. Each filter is processed by buildFilterClause,
// and the results are combined using each filter's Logic field.
//
// Parameters:
//   - filters: Array of filterCategory (filters with original indices)
//   - fieldMap: Maps field names to table names
//   - defaultTable: Used when a field is not found in the fieldMap
//   - flavor: SQL dialect (mysql, postgres, bigquery)
//   - useCollation: Whether to use MySQL COLLATE for case sensitivity
//   - castType: Optional explicit cast type for relative operators
//
// Returns:
//   - *SqlClause: Contains the combined SQL statement and all parameters
//   - error: If any filter processing fails
//
// Example:
//
//	filters := []filterCategory{
//	    {filter: filter0, index: 0},  // Logic: "AND"
//	    {filter: filter1, index: 1},  // Logic: "OR"
//	}
//	result, _ := combineFilterClauses(filters, fieldMap, "users", "mysql", false, "")
//	// Result.Statement: "(filter0_clause) AND (filter1_clause)"
func combineFilterClauses(filters []filterCategory, fieldMap map[string]string, defaultTable string, flavor string, useCollation bool, castType string) (*SqlClause, error) {
	result := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// If no filters, return empty clause
	if len(filters) == 0 {
		return result, nil
	}

	// Process each filter
	statements := make([]string, 0, len(filters))
	logics := make([]string, 0, len(filters))

	for _, fc := range filters {
		// Build the filter clause
		clause, err := buildFilterClause(fc.filter, fc.index, fieldMap, defaultTable, flavor, useCollation, castType)
		if err != nil {
			return nil, fmt.Errorf("failed to build filter at index %d: %w", fc.index, err)
		}

		// Skip empty clauses
		if clause.Statement == "" {
			continue
		}

		// Add the statement and logic
		statements = append(statements, clause.Statement)
		logics = append(logics, fc.filter.Logic)

		// Merge parameters
		for key, value := range clause.Parameters {
			result.Parameters[key] = value
		}
	}

	// If no statements were generated, return empty clause
	if len(statements) == 0 {
		return result, nil
	}

	// Combine statements using filter logic
	// The first filter doesn't need a leading logic operator
	combined := statements[0]
	for i := 1; i < len(statements); i++ {
		// Use the logic from the PREVIOUS filter to combine with the current one
		// This matches the pattern: filter0 AND filter1 OR filter2
		// where "AND" comes from filter0.Logic and "OR" comes from filter1.Logic
		logic := logics[i-1]
		combined += " " + logic + " " + statements[i]
	}

	result.Statement = combined
	return result, nil
}

// BuildFilterSql converts an array of filters into a complete SQL WHERE/HAVING clause.
//
// This is the main entry point for filter processing. It:
// 1. Splits filters into WHERE and HAVING categories (based on criteria with Key="having")
// 2. Processes each category separately using combineFilterClauses
// 3. Combines the WHERE and HAVING clauses into a single SQL statement
// 4. Returns all parameters from both clauses
//
// Parameters:
//   - filters: Array of filters to process
//   - fieldMap: Maps field names to table names
//   - defaultTable: Used when a field is not found in the fieldMap
//   - flavor: SQL dialect (mysql, postgres, bigquery)
//   - useCollation: Whether to use MySQL COLLATE for case sensitivity
//   - castType: Optional explicit cast type for relative operators
//
// Returns:
//   - *SqlClause: Contains the complete WHERE/HAVING SQL and all parameters
//   - error: If any filter processing fails
//
// Example:
//
//	filters := []*data.Filter{
//	    {
//	        Logic: "AND",
//	        Criteria: []Criterion{
//	            NewStringCriterion("status", "eq", "active"),
//	            NewStringCriterionOr("role", "eq", "admin"),
//	        },
//	    },
//	    {
//	        Logic: "AND",
//	        Criteria: []Criterion{
//	            NewStringCriterion("having", "gt", "5"),
//	        },
//	    },
//	}
//	result, _ := BuildFilterSql(filters, fieldMap, "users", "mysql", false, "")
//	// Result.Statement: "WHERE (`users`.`status` = :filter_0_criterion_0_status OR `users`.`role` = :filter_0_criterion_1_role) HAVING (`aggregate_field` > :filter_1_criterion_0_having)"
//	// Result.Parameters: {"filter_0_criterion_0_status": "active", "filter_0_criterion_1_role": "admin", "filter_1_criterion_0_having": "5"}
func BuildFilterSql(filters []*data.Filter, fieldMap map[string]string, defaultTable string, flavor string, useCollation bool, castType string, logger *zap.Logger) (*SqlClause, error) {
	if logger != nil {
		logger.Debug("Building filter SQL",
			zap.Int("filter_count", len(filters)),
			zap.String("default_table", defaultTable),
			zap.String("flavor", flavor),
			zap.Bool("use_collation", useCollation),
		)
	}

	result := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	// If no filters, return empty clause
	if len(filters) == 0 {
		return result, nil
	}

	// Split filters into WHERE and HAVING categories
	whereFilters, havingFilters := splitFilters(filters)

	if logger != nil {
		logger.Debug("Split filters",
			zap.Int("where_filter_count", len(whereFilters)),
			zap.Int("having_filter_count", len(havingFilters)),
		)
	}

	// Build WHERE clause
	var whereClause *SqlClause
	var err error
	if len(whereFilters) > 0 {
		whereClause, err = combineFilterClauses(whereFilters, fieldMap, defaultTable, flavor, useCollation, castType)
		if err != nil {
			if logger != nil {
				logger.Error("Failed to build WHERE clause", zap.Error(err))
			}
			return nil, fmt.Errorf("failed to build WHERE clause: %w", err)
		}
	}

	// Build HAVING clause
	var havingClause *SqlClause
	if len(havingFilters) > 0 {
		havingClause, err = combineFilterClauses(havingFilters, fieldMap, defaultTable, flavor, useCollation, castType)
		if err != nil {
			if logger != nil {
				logger.Error("Failed to build HAVING clause", zap.Error(err))
			}
			return nil, fmt.Errorf("failed to build HAVING clause: %w", err)
		}
	}

	// Combine WHERE and HAVING clauses
	statement := ""

	if whereClause != nil && whereClause.Statement != "" {
		statement = "WHERE " + whereClause.Statement
		// Merge WHERE parameters
		for key, value := range whereClause.Parameters {
			result.Parameters[key] = value
		}
	}

	if havingClause != nil && havingClause.Statement != "" {
		if statement != "" {
			statement += " "
		}
		statement += "HAVING " + havingClause.Statement
		// Merge HAVING parameters
		for key, value := range havingClause.Parameters {
			result.Parameters[key] = value
		}
	}

	result.Statement = statement

	if logger != nil {
		logger.Debug("Built filter SQL",
			zap.String("statement", statement),
			zap.Int("parameter_count", len(result.Parameters)),
		)
	}

	return result, nil
}

// BuildWhereSql builds only the WHERE clause from filters (excludes HAVING filters).
// This is used when WHERE and HAVING need to be built separately (e.g., with GROUP BY).
func BuildWhereSql(filters []*data.Filter, fieldMap map[string]string, defaultTable string, flavor string, useCollation bool, castType string, logger *zap.Logger) (*SqlClause, error) {
	result := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	if len(filters) == 0 {
		return result, nil
	}

	// Split filters and only use WHERE filters
	whereFilters, _ := splitFilters(filters)

	if len(whereFilters) == 0 {
		return result, nil
	}

	// Build WHERE clause
	whereClause, err := combineFilterClauses(whereFilters, fieldMap, defaultTable, flavor, useCollation, castType)
	if err != nil {
		if logger != nil {
			logger.Error("Failed to build WHERE clause", zap.Error(err))
		}
		return nil, fmt.Errorf("failed to build WHERE clause: %w", err)
	}

	if whereClause != nil && whereClause.Statement != "" {
		result.Statement = "WHERE " + whereClause.Statement
		// Merge WHERE parameters
		for key, value := range whereClause.Parameters {
			result.Parameters[key] = value
		}
	}

	return result, nil
}

// BuildHavingSql builds only the HAVING clause from filters (excludes WHERE filters).
// This is used when WHERE and HAVING need to be built separately (e.g., with GROUP BY).
func BuildHavingSql(filters []*data.Filter, fieldMap map[string]string, defaultTable string, flavor string, useCollation bool, castType string, logger *zap.Logger) (*SqlClause, error) {
	result := &SqlClause{
		Statement:  "",
		Parameters: make(map[string]string),
	}

	if len(filters) == 0 {
		return result, nil
	}

	// Split filters and only use HAVING filters
	_, havingFilters := splitFilters(filters)

	if len(havingFilters) == 0 {
		return result, nil
	}

	// Build HAVING clause
	havingClause, err := combineFilterClauses(havingFilters, fieldMap, defaultTable, flavor, useCollation, castType)
	if err != nil {
		if logger != nil {
			logger.Error("Failed to build HAVING clause", zap.Error(err))
		}
		return nil, fmt.Errorf("failed to build HAVING clause: %w", err)
	}

	if havingClause != nil && havingClause.Statement != "" {
		result.Statement = "HAVING " + havingClause.Statement
		// Merge HAVING parameters
		for key, value := range havingClause.Parameters {
			result.Parameters[key] = value
		}
	}

	return result, nil
}
