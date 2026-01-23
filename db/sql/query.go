package sql

import (
	"strconv"
	"strings"

	"github.com/endor42/common-go/data"
	"go.uber.org/zap"
)

const (
	DefaultLimit  = 1000
	DefaultOffset = 0

	FlavorMysql    = "mysql"
	FlavorPostgres = "postgres"
	FlavorBigQuery = "bigquery"
)

type QueryBuilder struct {
	Flavor     string
	Filters    []*data.Filter
	Sorts      []*data.Sort
	Displays   []*data.Display
	Table      string
	Joins      []Join
	Fields     []string
	FieldMap   map[string]string
	GroupBy    []string // Fields to group by (for GROUP BY clause)
	Limit      int
	Offset     int
	Statement  string
	Parameters map[string]string
	Logger     *zap.Logger // Optional logger for debugging
}

type Query interface {
	GetSql() string
	GetParamsAsInterface() map[string]interface{}
}

// GetJoins implements the Joiner interface
func (q *QueryBuilder) GetJoins() []Join {
	return q.Joins
}

func NewSqlQuery(table string) *QueryBuilder {
	return &QueryBuilder{
		Flavor:     FlavorMysql,
		Filters:    []*data.Filter{},
		Sorts:      []*data.Sort{},
		Displays:   []*data.Display{},
		Table:      table,
		Joins:      []Join{},
		Fields:     []string{"*"},
		FieldMap:   map[string]string{},
		Limit:      DefaultLimit,
		Offset:     DefaultOffset,
		Statement:  "",
		Parameters: map[string]string{},
	}
}

func (q *QueryBuilder) GetSql() string {
	q.build()
	return q.Statement
}

// GetParamsAsInterface returns the query parameters as map[string]interface{}.
// This is useful for sqlx.BindNamed() which requires map[string]interface{}.
// The method uses ConvertParamsToInterface() helper to perform the conversion.
func (q *QueryBuilder) GetParamsAsInterface() map[string]interface{} {
	return ConvertParamsToInterface(q.Parameters)
}

func (q *QueryBuilder) build() {
	if q.Logger != nil {
		q.Logger.Debug("Building SQL query",
			zap.String("table", q.Table),
			zap.String("flavor", q.Flavor),
			zap.Int("filter_count", len(q.Filters)),
			zap.Int("sort_count", len(q.Sorts)),
			zap.Int("join_count", len(q.Joins)),
		)
	}

	sql := ""

	// Build SELECT clause
	sql = q.buildSelect()

	// Build FROM clause
	sql += q.buildFrom()

	// Build JOIN clauses
	sql += q.buildJoins()

	// Build WHERE clause (filters rows before grouping)
	sql += q.buildWhere()

	// Build GROUP BY clause
	sql += q.buildGroupBy()

	// Build HAVING clause (filters groups after aggregation)
	sql += q.buildHaving()

	// Build ORDER BY clause
	sql += q.buildSort()

	// Build LIMIT and OFFSET clauses
	sql += q.buildLimit()
	sql += q.buildOffset()

	q.Statement = sql

	if q.Logger != nil {
		q.Logger.Debug("Generated SQL query",
			zap.String("sql", sql),
			zap.Int("parameter_count", len(q.Parameters)),
		)
	}
}

func (q *QueryBuilder) buildSelect() string {
	// If Displays is set and not empty, use it for field selection
	if len(q.Displays) > 0 {
		fields := make([]string, 0, len(q.Displays))
		for _, display := range q.Displays {
			var fieldName string

			// Check if this is a valid aggregate expression
			if isValidAggregateExpression(display.Field) {
				// Use aggregate expression as-is (don't quote or qualify)
				fieldName = display.Field
			} else {
				// Get the safe field name (with table qualification)
				fieldName = q.getSafeFieldName(display.Field)
			}

			// Add alias if present
			if display.Alias != "" {
				fieldName += " AS " + display.Alias
			}

			fields = append(fields, fieldName)
		}
		return "SELECT " + strings.Join(fields, ", ")
	}

	// Fall back to Fields if Displays is not set
	return "SELECT " + strings.Join(q.Fields, ", ")
}

func (q *QueryBuilder) buildFrom() string {
	return " FROM " + q.Quote(q.Escape(q.Table))
}

func (q *QueryBuilder) buildLimit() string {
	return " LIMIT " + strconv.Itoa(q.Limit)
}

func (q *QueryBuilder) buildOffset() string {
	return " OFFSET " + strconv.Itoa(q.Offset)
}

func (q *QueryBuilder) buildJoins() string {
	// If no joins are specified, return empty string
	if len(q.Joins) == 0 {
		return ""
	}

	// Build JOIN clauses
	joinClauses := make([]string, 0, len(q.Joins))
	for _, join := range q.Joins {
		// Build the join clause
		joinClause := q.buildJoinClause(join)
		joinClauses = append(joinClauses, joinClause)
	}

	return " " + strings.Join(joinClauses, " ")
}

func (q *QueryBuilder) buildJoinClause(join Join) string {
	// Get the join type (INNER, LEFT, RIGHT, FULL)
	joinType := join.Type
	if joinType == "" {
		joinType = JoinTypeInner // Default to INNER JOIN
	}

	// Build the foreign table reference
	foreignTable := q.Quote(q.Escape(join.Foreigner.Table))

	// Add alias if present
	if join.Foreigner.Alias != "" {
		foreignTable += " AS " + q.Quote(q.Escape(join.Foreigner.Alias))
	}

	// Build the ON condition
	// Owner side (left side of the join condition)
	ownerTableName := join.Owner.Table
	if ownerTableName == "" {
		ownerTableName = q.Table // Default to main table
	}
	ownerField := q.Quote(q.Escape(ownerTableName)) + "." + q.Quote(q.Escape(join.Owner.Field))

	// Foreigner side (right side of the join condition)
	foreignerTableName := join.Foreigner.Table
	if join.Foreigner.Alias != "" {
		foreignerTableName = join.Foreigner.Alias // Use alias if present
	}
	foreignField := q.Quote(q.Escape(foreignerTableName)) + "." + q.Quote(q.Escape(join.Foreigner.Field))

	// Build the complete JOIN clause
	return joinType + " JOIN " + foreignTable + " ON " + ownerField + " = " + foreignField
}

// buildWhere builds the WHERE clause from filters.
// It processes only WHERE filters (excludes HAVING filters).
// The resulting SQL clause and parameters are merged into the query builder.
func (q *QueryBuilder) buildWhere() string {
	// If no filters, return empty string
	if len(q.Filters) == 0 {
		return ""
	}

	if q.Logger != nil {
		q.Logger.Debug("Building WHERE clause",
			zap.Int("filter_count", len(q.Filters)),
		)
	}

	// Build only the WHERE clause (excludes HAVING filters)
	clause, err := BuildWhereSql(q.Filters, q.FieldMap, q.Table, q.Flavor, false, "", q.Logger)
	if err != nil {
		if q.Logger != nil {
			q.Logger.Error("Failed to build WHERE SQL",
				zap.Error(err),
			)
		}
		// Return empty string to avoid breaking the query
		return ""
	}

	// Merge parameters into query builder
	for key, value := range clause.Parameters {
		q.Parameters[key] = value
	}

	if q.Logger != nil {
		q.Logger.Debug("Built WHERE clause",
			zap.String("clause", clause.Statement),
			zap.Int("parameter_count", len(clause.Parameters)),
		)
	}

	// Return the WHERE clause with leading space (only if not empty)
	if clause.Statement == "" {
		return ""
	}
	return " " + clause.Statement
}

// buildHaving builds the HAVING clause from filters.
// It processes only HAVING filters (filters with aggregate expressions).
// The resulting SQL clause and parameters are merged into the query builder.
func (q *QueryBuilder) buildHaving() string {
	// If no filters, return empty string
	if len(q.Filters) == 0 {
		return ""
	}

	if q.Logger != nil {
		q.Logger.Debug("Building HAVING clause",
			zap.Int("filter_count", len(q.Filters)),
		)
	}

	// Build only the HAVING clause (excludes WHERE filters)
	clause, err := BuildHavingSql(q.Filters, q.FieldMap, q.Table, q.Flavor, false, "", q.Logger)
	if err != nil {
		if q.Logger != nil {
			q.Logger.Error("Failed to build HAVING SQL",
				zap.Error(err),
			)
		}
		// Return empty string to avoid breaking the query
		return ""
	}

	// Merge parameters into query builder
	for key, value := range clause.Parameters {
		q.Parameters[key] = value
	}

	if q.Logger != nil {
		q.Logger.Debug("Built HAVING clause",
			zap.String("clause", clause.Statement),
			zap.Int("parameter_count", len(clause.Parameters)),
		)
	}

	// Return the HAVING clause with leading space (only if not empty)
	if clause.Statement == "" {
		return ""
	}
	return " " + clause.Statement
}

func (q *QueryBuilder) buildSort() string {
	// If no sorts are specified, return empty string
	if len(q.Sorts) == 0 {
		return ""
	}

	// Build ORDER BY clause with multiple sort fields
	sortClauses := make([]string, 0, len(q.Sorts))
	for _, sort := range q.Sorts {
		var fieldName string

		// Check if the sort field is an alias from the Displays
		isAlias := false
		for _, display := range q.Displays {
			if display.Alias == sort.Field {
				// This is an alias - use it without table qualification
				fieldName = q.Quote(q.Escape(sort.Field))
				isAlias = true
				break
			}
		}

		// If not an alias, get the safe field name (with table qualification)
		if !isAlias {
			fieldName = q.getSafeFieldName(sort.Field)
		}

		// Add the sort direction
		sortClause := fieldName + " " + sort.Direction
		sortClauses = append(sortClauses, sortClause)
	}

	return " ORDER BY " + strings.Join(sortClauses, ", ")
}

func (q *QueryBuilder) buildGroupBy() string {
	// If no GROUP BY fields are specified, return empty string
	if len(q.GroupBy) == 0 {
		return ""
	}

	// Build GROUP BY clause with multiple fields
	fields := make([]string, 0, len(q.GroupBy))
	for _, field := range q.GroupBy {
		// Get the safe field name (with table qualification)
		fieldName := q.getSafeFieldName(field)
		fields = append(fields, fieldName)
	}

	return " GROUP BY " + strings.Join(fields, ", ")
}

func (q *QueryBuilder) getSafeFieldName(field string) string {
	return GetSafeFieldName(field, q.FieldMap, q.Table, q.Flavor)
}

func (q *QueryBuilder) tabledFieldName(field string, tableName string) string {
	return TabledFieldName(field, tableName, q.Flavor)
}

// Escape a SQL string for use with MySQL
func (q *QueryBuilder) Escape(name string) string {
	return Escape(name)
}

// Quote SQL string based on the database flavor
func (q *QueryBuilder) Quote(name string) string {
	return Quote(name, q.Flavor)
}
