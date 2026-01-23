package sql

import (
	"testing"

	"github.com/endor42/common-go/data"
)

// TestGetSafeFieldName tests the getSafeFieldName method
func TestGetSafeFieldName(t *testing.T) {
	tests := []struct {
		name        string
		table       string
		field       string
		fieldMap    map[string]string
		expected    string
		description string
	}{
		{
			name:        "simple field with default table",
			table:       "users",
			field:       "name",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name`",
			description: "Should use default table when field not in fieldMap",
		},
		{
			name:        "field with mapped table",
			table:       "users",
			field:       "email",
			fieldMap:    map[string]string{"email": "profiles"},
			expected:    "`profiles`.`email`",
			description: "Should use mapped table when field is in fieldMap",
		},
		{
			name:        "field with having keyword in fieldMap",
			table:       "users",
			field:       "count",
			fieldMap:    map[string]string{"count": "having"},
			expected:    "`users`.`count`",
			description: "Should use default table when fieldMap value is 'having'",
		},
		{
			name:        "field with special characters",
			table:       "users",
			field:       "user's_name",
			fieldMap:    map[string]string{},
			expected:    "`users`.`user\\'s_name`",
			description: "Should escape special characters in field name",
		},
		{
			name:        "table with special characters",
			table:       "user's_table",
			field:       "name",
			fieldMap:    map[string]string{},
			expected:    "`user\\'s_table`.`name`",
			description: "Should escape special characters in table name",
		},
		{
			name:        "field with backticks",
			table:       "users",
			field:       "na`me",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name`",
			description: "Should remove backticks from field name",
		},
		{
			name:        "table with backticks",
			table:       "us`ers",
			field:       "name",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name`",
			description: "Should remove backticks from table name",
		},
		{
			name:        "field with newline character",
			table:       "users",
			field:       "name\ntest",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name\\ntest`",
			description: "Should escape newline characters",
		},
		{
			name:        "field with carriage return",
			table:       "users",
			field:       "name\rtest",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name\\rtest`",
			description: "Should escape carriage return characters",
		},
		{
			name:        "field with backslash",
			table:       "users",
			field:       "name\\test",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name\\\\test`",
			description: "Should escape backslash characters",
		},
		{
			name:        "field with double quotes",
			table:       "users",
			field:       `name"test`,
			fieldMap:    map[string]string{},
			expected:    "`users`.`name\\\\\"test`",
			description: "Should escape double quotes (backslash is escaped first, then quote)",
		},
		{
			name:        "multiple fields in fieldMap",
			table:       "users",
			field:       "address",
			fieldMap:    map[string]string{"email": "profiles", "address": "locations", "phone": "contacts"},
			expected:    "`locations`.`address`",
			description: "Should correctly map field when multiple mappings exist",
		},
		{
			name:        "field not in fieldMap with multiple mappings",
			table:       "users",
			field:       "name",
			fieldMap:    map[string]string{"email": "profiles", "address": "locations"},
			expected:    "`users`.`name`",
			description: "Should use default table when field not in fieldMap with multiple mappings",
		},
		{
			name:        "empty field name",
			table:       "users",
			field:       "",
			fieldMap:    map[string]string{},
			expected:    "`users`.``",
			description: "Should handle empty field name",
		},
		{
			name:        "field with dots (qualified name)",
			table:       "users",
			field:       "profile.name",
			fieldMap:    map[string]string{},
			expected:    "`users`.`name`",
			description: "Should extract field name from qualified name and use default table",
		},
		{
			name:        "wildcard field (all fields)",
			table:       "users",
			field:       "*",
			fieldMap:    map[string]string{},
			expected:    "`users`.`*`",
			description: "Should handle wildcard * field for selecting all fields",
		},
		{
			name:        "wildcard field with mapped table",
			table:       "users",
			field:       "*",
			fieldMap:    map[string]string{"*": "profiles"},
			expected:    "`profiles`.`*`",
			description: "Should use mapped table for wildcard field",
		},
		{
			name:        "wildcard field mapped to having",
			table:       "users",
			field:       "*",
			fieldMap:    map[string]string{"*": "having"},
			expected:    "`users`.`*`",
			description: "Should use default table when wildcard is mapped to 'having'",
		},
		{
			name:        "all fields mapped to pseudo table",
			table:       "users",
			field:       "name",
			fieldMap:    map[string]string{"*": "pseudo_table", "name": "pseudo_table", "email": "pseudo_table"},
			expected:    "`pseudo_table`.`name`",
			description: "Should use pseudo table when field is mapped along with wildcard",
		},
		{
			name:        "field mapped to different table than wildcard",
			table:       "users",
			field:       "email",
			fieldMap:    map[string]string{"*": "profiles", "email": "contacts"},
			expected:    "`contacts`.`email`",
			description: "Should use specific field mapping over wildcard mapping",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewSqlQuery(tt.table)
			q.FieldMap = tt.fieldMap

			result := q.getSafeFieldName(tt.field)

			if result != tt.expected {
				t.Errorf("%s\ngetSafeFieldName() = %q, expected %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestTabledFieldName tests the tabledFieldName method
func TestTabledFieldName(t *testing.T) {
	tests := []struct {
		name        string
		field       string
		tableName   string
		expected    string
		description string
	}{
		{
			name:        "simple field and table",
			field:       "name",
			tableName:   "users",
			expected:    "`users`.`name`",
			description: "Should create qualified field name",
		},
		{
			name:        "field with special characters",
			field:       "user's_name",
			tableName:   "users",
			expected:    "`users`.`user\\'s_name`",
			description: "Should escape special characters in field",
		},
		{
			name:        "table with special characters",
			field:       "name",
			tableName:   "user's_table",
			expected:    "`user\\'s_table`.`name`",
			description: "Should escape special characters in table",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewSqlQuery("default_table")

			result := q.tabledFieldName(tt.field, tt.tableName)

			if result != tt.expected {
				t.Errorf("%s\ntabledFieldName() = %q, expected %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuild tests the build method which constructs the complete SQL statement
func TestBuild(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "simple select all from table",
			setup: func() *QueryBuilder {
				return NewSqlQuery("users")
			},
			expected:    "SELECT * FROM `users` LIMIT 1000 OFFSET 0",
			description: "Should generate basic SELECT * with default limit and offset",
		},
		{
			name: "select all with custom limit",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Limit = 50
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 50 OFFSET 0",
			description: "Should generate SELECT * with custom limit",
		},
		{
			name: "select all with custom offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Offset = 100
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 1000 OFFSET 100",
			description: "Should generate SELECT * with custom offset",
		},
		{
			name: "select all with custom limit and offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Limit = 25
				q.Offset = 50
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 25 OFFSET 50",
			description: "Should generate SELECT * with custom limit and offset",
		},
		{
			name: "select specific fields",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"id", "name", "email"}
				return q
			},
			expected:    "SELECT id, name, email FROM `users` LIMIT 1000 OFFSET 0",
			description: "Should generate SELECT with specific fields",
		},
		{
			name: "select specific fields with custom limit and offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"id", "name"}
				q.Limit = 10
				q.Offset = 20
				return q
			},
			expected:    "SELECT id, name FROM `users` LIMIT 10 OFFSET 20",
			description: "Should generate SELECT with specific fields, custom limit and offset",
		},
		{
			name: "select from table with special characters",
			setup: func() *QueryBuilder {
				return NewSqlQuery("user's_table")
			},
			expected:    "SELECT * FROM `user\\'s_table` LIMIT 1000 OFFSET 0",
			description: "Should escape special characters in table name",
		},
		{
			name: "select single field",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"email"}
				return q
			},
			expected:    "SELECT email FROM `users` LIMIT 1000 OFFSET 0",
			description: "Should generate SELECT with single field",
		},
		{
			name: "select with zero limit",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Limit = 0
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 0 OFFSET 0",
			description: "Should handle zero limit",
		},
		{
			name: "select with large limit",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Limit = 999999
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 999999 OFFSET 0",
			description: "Should handle large limit values",
		},
		{
			name: "select with large offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Offset = 500000
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 1000 OFFSET 500000",
			description: "Should handle large offset values",
		},
		{
			name: "select many fields",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"id", "name", "email", "phone", "address", "city", "country"}
				return q
			},
			expected:    "SELECT id, name, email, phone, address, city, country FROM `users` LIMIT 1000 OFFSET 0",
			description: "Should handle multiple fields",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			q.build()

			if q.Statement != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, q.Statement, tt.expected)
			}
		})
	}
}

// TestGetSql tests the GetSql method which calls build and returns the statement
func TestGetSql(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "simple query",
			setup: func() *QueryBuilder {
				return NewSqlQuery("products")
			},
			expected:    "SELECT * FROM `products` LIMIT 1000 OFFSET 0",
			description: "Should return complete SQL statement",
		},
		{
			name: "query with custom fields and pagination",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("orders")
				q.Fields = []string{"id", "total", "status"}
				q.Limit = 20
				q.Offset = 40
				return q
			},
			expected:    "SELECT id, total, status FROM `orders` LIMIT 20 OFFSET 40",
			description: "Should return SQL with custom fields and pagination",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.GetSql()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildFlavorMySQL tests MySQL-specific SQL generation
func TestBuildFlavorMySQL(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "mysql simple select with backticks",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorMysql
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 1000 OFFSET 0",
			description: "MySQL should use backticks for identifiers",
		},
		{
			name: "mysql select with special characters in table",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("user's_table")
				q.Flavor = FlavorMysql
				return q
			},
			expected:    "SELECT * FROM `user\\'s_table` LIMIT 1000 OFFSET 0",
			description: "MySQL should escape special characters and use backticks",
		},
		{
			name: "mysql with custom limit and offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("products")
				q.Flavor = FlavorMysql
				q.Limit = 50
				q.Offset = 100
				return q
			},
			expected:    "SELECT * FROM `products` LIMIT 50 OFFSET 100",
			description: "MySQL should not quote LIMIT and OFFSET values",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			q.build()

			if q.Statement != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, q.Statement, tt.expected)
			}
		})
	}
}

// TestBuildFlavorPostgres tests PostgreSQL-specific SQL generation
func TestBuildFlavorPostgres(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "postgres simple select with double quotes",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorPostgres
				return q
			},
			expected:    "SELECT * FROM \"users\" LIMIT 1000 OFFSET 0",
			description: "PostgreSQL should use double quotes for identifiers",
		},
		{
			name: "postgres select with special characters in table",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("user's_table")
				q.Flavor = FlavorPostgres
				return q
			},
			expected:    "SELECT * FROM \"user\\'s_table\" LIMIT 1000 OFFSET 0",
			description: "PostgreSQL should escape special characters and use double quotes",
		},
		{
			name: "postgres with custom limit and offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("products")
				q.Flavor = FlavorPostgres
				q.Limit = 50
				q.Offset = 100
				return q
			},
			expected:    "SELECT * FROM \"products\" LIMIT 50 OFFSET 100",
			description: "PostgreSQL should not quote LIMIT and OFFSET values",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			q.build()

			if q.Statement != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, q.Statement, tt.expected)
			}
		})
	}
}

// TestBuildFlavorBigQuery tests BigQuery-specific SQL generation
func TestBuildFlavorBigQuery(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "bigquery simple select with backticks",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorBigQuery
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 1000 OFFSET 0",
			description: "BigQuery should use backticks for identifiers",
		},
		{
			name: "bigquery select with special characters in table",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("user's_table")
				q.Flavor = FlavorBigQuery
				return q
			},
			expected:    "SELECT * FROM `user\\'s_table` LIMIT 1000 OFFSET 0",
			description: "BigQuery should escape special characters and use backticks",
		},
		{
			name: "bigquery with custom limit and offset",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("products")
				q.Flavor = FlavorBigQuery
				q.Limit = 50
				q.Offset = 100
				return q
			},
			expected:    "SELECT * FROM `products` LIMIT 50 OFFSET 100",
			description: "BigQuery should not quote LIMIT and OFFSET values",
		},
		{
			name: "bigquery with project.dataset.table format",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("my-project.my_dataset.my_table")
				q.Flavor = FlavorBigQuery
				return q
			},
			expected:    "SELECT * FROM `my-project.my_dataset.my_table` LIMIT 1000 OFFSET 0",
			description: "BigQuery should handle project.dataset.table format with backticks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			q.build()

			if q.Statement != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, q.Statement, tt.expected)
			}
		})
	}
}

// TestBuildSelectWithDisplays tests the buildSelect method with field aliasing using Displays
func TestBuildSelectWithDisplays(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "single display without alias",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"id": "assessments",
				}
				d1 := data.NewDisplay("id")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `assessments`.`id`",
			description: "Should generate SELECT with qualified field name",
		},
		{
			name: "single display with alias",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("candidates")
				q.FieldMap = map[string]string{
					"candidate.firstName": "candidates",
				}
				d1 := data.NewDisplay("candidate.firstName", "fName")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `candidates`.`firstName` AS fName",
			description: "Should generate SELECT with alias",
		},
		{
			name: "multiple displays without aliases",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"id":           "assessments",
					"candidate.id": "candidates",
				}
				d1 := data.NewDisplay("id")
				d2 := data.NewDisplay("candidate.id")
				q.Displays = []*data.Display{d1, d2}
				return q
			},
			expected:    "SELECT `assessments`.`id`, `candidates`.`id`",
			description: "Should generate SELECT with multiple qualified fields",
		},
		{
			name: "multiple displays with mixed aliases",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"id":                  "assessments",
					"candidate.id":        "candidates",
					"candidate.firstName": "candidates",
				}
				d1 := data.NewDisplay("id")
				d2 := data.NewDisplay("candidate.firstName", "fName")
				d3 := data.NewDisplay("candidate.id")
				q.Displays = []*data.Display{d1, d2, d3}
				return q
			},
			expected:    "SELECT `assessments`.`id`, `candidates`.`firstName` AS fName, `candidates`.`id`",
			description: "Should generate SELECT with mixed aliased and non-aliased fields",
		},
		{
			name: "display with wildcard in fieldmap",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"*":  "candidates",
					"id": "assessments",
				}
				d1 := data.NewDisplay("id")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `assessments`.`id`",
			description: "Should use specific field mapping over wildcard",
		},
		{
			name: "display with bigquery project.dataset.table format",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"organisation": "connect-f7e5b.staging_reporting.candidates",
				}
				d1 := data.NewDisplay("organisation", "org")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `connect-f7e5b.staging_reporting.candidates`.`organisation` AS org",
			description: "Should handle BigQuery project.dataset.table format with alias",
		},
		{
			name: "display with backticks in fieldmap keys",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"`id`": "assessments",
					"id":   "assessments",
				}
				d1 := data.NewDisplay("id")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `assessments`.`id`",
			description: "Should handle fieldmap with backticks in keys",
		},
		{
			name: "display with qualified field name",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"candidates.id": "candidates",
				}
				d1 := data.NewDisplay("candidates.id")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT `candidates`.`id`",
			description: "Should handle qualified field names in Display",
		},
		{
			name: "empty displays falls back to fields",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"id", "name"}
				q.Displays = []*data.Display{}
				return q
			},
			expected:    "SELECT id, name",
			description: "Should fall back to Fields when Displays is empty",
		},
		{
			name: "nil displays falls back to fields",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Fields = []string{"*"}
				q.Displays = nil
				return q
			},
			expected:    "SELECT *",
			description: "Should fall back to Fields when Displays is nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.buildSelect()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildSelectWithDisplaysPostgres tests PostgreSQL-specific display formatting
func TestBuildSelectWithDisplaysPostgres(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "postgres display with alias",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("candidates")
				q.Flavor = FlavorPostgres
				q.FieldMap = map[string]string{
					"candidate.firstName": "candidates",
				}
				d1 := data.NewDisplay("candidate.firstName", "fName")
				q.Displays = []*data.Display{d1}
				return q
			},
			expected:    "SELECT \"candidates\".\"firstName\" AS fName",
			description: "PostgreSQL should use double quotes for identifiers",
		},
		{
			name: "postgres multiple displays",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.Flavor = FlavorPostgres
				q.FieldMap = map[string]string{
					"id":           "assessments",
					"candidate.id": "candidates",
				}
				d1 := data.NewDisplay("id")
				d2 := data.NewDisplay("candidate.id")
				q.Displays = []*data.Display{d1, d2}
				return q
			},
			expected:    "SELECT \"assessments\".\"id\", \"candidates\".\"id\"",
			description: "PostgreSQL should use double quotes for multiple fields",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.buildSelect()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildSort tests the buildSort method
func TestBuildSort(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "no sorts returns empty string",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Sorts = []*data.Sort{}
				return q
			},
			expected:    "",
			description: "Should return empty string when no sorts are specified",
		},
		{
			name: "single sort ascending",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s, _ := data.NewSort("name")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY `users`.`name` ASC",
			description: "Should build ORDER BY clause with single ascending sort",
		},
		{
			name: "single sort descending",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s, _ := data.NewSortDesc("createdAt")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY `users`.`createdAt` DESC",
			description: "Should build ORDER BY clause with single descending sort",
		},
		{
			name: "multiple sorts",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s1, _ := data.NewSortDesc("createdAt")
				s2, _ := data.NewSort("name")
				q.Sorts = []*data.Sort{s1, s2}
				return q
			},
			expected:    " ORDER BY `users`.`createdAt` DESC, `users`.`name` ASC",
			description: "Should build ORDER BY clause with multiple sorts in order",
		},
		{
			name: "sort with field mapping",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"candidate.name": "candidates",
				}
				s, _ := data.NewSort("candidate.name")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY `candidates`.`name` ASC",
			description: "Should use field mapping for sort field",
		},
		{
			name: "multiple sorts with mixed field mappings",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"id":             "assessments",
					"candidate.name": "candidates",
					"score":          "assessments",
				}
				s1, _ := data.NewSortDesc("candidate.name")
				s2, _ := data.NewSort("score")
				s3, _ := data.NewSort("id")
				q.Sorts = []*data.Sort{s1, s2, s3}
				return q
			},
			expected:    " ORDER BY `candidates`.`name` DESC, `assessments`.`score` ASC, `assessments`.`id` ASC",
			description: "Should handle multiple sorts with different table mappings",
		},
		{
			name: "sort with postgres flavor",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorPostgres
				s, _ := data.NewSortDesc("email")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY \"users\".\"email\" DESC",
			description: "Should use double quotes for PostgreSQL flavor",
		},
		{
			name: "sort with bigquery flavor and project.dataset.table",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.Flavor = FlavorBigQuery
				q.FieldMap = map[string]string{
					"organisation": "connect-f7e5b.staging_reporting.candidates",
				}
				s, _ := data.NewSort("organisation")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY `connect-f7e5b.staging_reporting.candidates`.`organisation` ASC",
			description: "Should handle BigQuery project.dataset.table format in sorts",
		},
		{
			name: "sort with special characters in field name",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s, _ := data.NewSort("user's_name")
				q.Sorts = []*data.Sort{s}
				return q
			},
			expected:    " ORDER BY `users`.`user\\'s_name` ASC",
			description: "Should escape special characters in sort field names",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.buildSort()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildWithSort tests complete SQL generation with ORDER BY clause
func TestBuildWithSort(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "simple query with single sort",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s, _ := data.NewSort("name")
				q.Sorts = []*data.Sort{s}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM `users` ORDER BY `users`.`name` ASC LIMIT 10 OFFSET 0",
			description: "Should generate complete SQL with ORDER BY clause",
		},
		{
			name: "query with displays and sort",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("candidates")
				q.FieldMap = map[string]string{
					"id":                  "candidates",
					"candidate.firstName": "candidates",
				}
				d1 := data.NewDisplay("id")
				d2 := data.NewDisplay("candidate.firstName", "fName")
				q.Displays = []*data.Display{d1, d2}
				s, _ := data.NewSortDesc("candidate.firstName")
				q.Sorts = []*data.Sort{s}
				q.Limit = 5
				q.Offset = 0
				return q
			},
			expected:    "SELECT `candidates`.`id`, `candidates`.`firstName` AS fName FROM `candidates` ORDER BY `candidates`.`firstName` DESC LIMIT 5 OFFSET 0",
			description: "Should generate SQL with displays and sorting",
		},
		{
			name: "query with multiple sorts",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				s1, _ := data.NewSortDesc("createdAt")
				s2, _ := data.NewSort("name")
				q.Sorts = []*data.Sort{s1, s2}
				q.Limit = 20
				q.Offset = 10
				return q
			},
			expected:    "SELECT * FROM `users` ORDER BY `users`.`createdAt` DESC, `users`.`name` ASC LIMIT 20 OFFSET 10",
			description: "Should generate SQL with multiple sort fields",
		},
		{
			name: "postgres query with sort",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorPostgres
				s, _ := data.NewSortDesc("email")
				q.Sorts = []*data.Sort{s}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM \"users\" ORDER BY \"users\".\"email\" DESC LIMIT 10 OFFSET 0",
			description: "Should generate PostgreSQL SQL with ORDER BY",
		},
		{
			name: "query without sorts",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Sorts = []*data.Sort{}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 10 OFFSET 0",
			description: "Should generate SQL without ORDER BY when no sorts specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.GetSql()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildJoins tests the buildJoins method
func TestBuildJoins(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "no joins returns empty string",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{}
				return q
			},
			expected:    "",
			description: "Should return empty string when no joins are specified",
		},
		{
			name: "single inner join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: JoinTypeInner,
					},
				}
				return q
			},
			expected:    " INNER JOIN `profiles` ON `users`.`id` = `profiles`.`user_id`",
			description: "Should build INNER JOIN clause",
		},
		{
			name: "single left join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "orders",
							Field: "user_id",
						},
						Type: JoinTypeLeft,
					},
				}
				return q
			},
			expected:    " LEFT JOIN `orders` ON `users`.`id` = `orders`.`user_id`",
			description: "Should build LEFT JOIN clause",
		},
		{
			name: "join with alias",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "assessments",
							Field: "candidate_id",
						},
						Foreigner: Member{
							Table: "candidates",
							Field: "id",
							Alias: "c",
						},
						Type: JoinTypeLeft,
					},
				}
				return q
			},
			expected:    " LEFT JOIN `candidates` AS `c` ON `assessments`.`candidate_id` = `c`.`id`",
			description: "Should build JOIN with table alias",
		},
		{
			name: "multiple joins",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("orders")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "orders",
							Field: "user_id",
						},
						Foreigner: Member{
							Table: "users",
							Field: "id",
						},
						Type: JoinTypeInner,
					},
					{
						Owner: Member{
							Table: "orders",
							Field: "product_id",
						},
						Foreigner: Member{
							Table: "products",
							Field: "id",
						},
						Type: JoinTypeLeft,
					},
				}
				return q
			},
			expected:    " INNER JOIN `users` ON `orders`.`user_id` = `users`.`id` LEFT JOIN `products` ON `orders`.`product_id` = `products`.`id`",
			description: "Should build multiple JOIN clauses",
		},
		{
			name: "join with default type (inner)",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: "", // Empty type should default to INNER
					},
				}
				return q
			},
			expected:    " INNER JOIN `profiles` ON `users`.`id` = `profiles`.`user_id`",
			description: "Should default to INNER JOIN when type is empty",
		},
		{
			name: "join with postgres flavor",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorPostgres
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: JoinTypeLeft,
					},
				}
				return q
			},
			expected:    " LEFT JOIN \"profiles\" ON \"users\".\"id\" = \"profiles\".\"user_id\"",
			description: "Should use double quotes for PostgreSQL flavor",
		},
		{
			name: "right join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "department_id",
						},
						Foreigner: Member{
							Table: "departments",
							Field: "id",
						},
						Type: JoinTypeRight,
					},
				}
				return q
			},
			expected:    " RIGHT JOIN `departments` ON `users`.`department_id` = `departments`.`id`",
			description: "Should build RIGHT JOIN clause",
		},
		{
			name: "full outer join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: JoinTypeFull,
					},
				}
				return q
			},
			expected:    " FULL JOIN `profiles` ON `users`.`id` = `profiles`.`user_id`",
			description: "Should build FULL OUTER JOIN clause",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.buildJoins()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestBuildWithJoins tests complete SQL generation with JOIN clauses
func TestBuildWithJoins(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *QueryBuilder
		expected    string
		description string
	}{
		{
			name: "simple query with single join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: JoinTypeLeft,
					},
				}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM `users` LEFT JOIN `profiles` ON `users`.`id` = `profiles`.`user_id` LIMIT 10 OFFSET 0",
			description: "Should generate complete SQL with JOIN clause",
		},
		{
			name: "query with displays and join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("assessments")
				q.FieldMap = map[string]string{
					"id":              "assessments",
					"title":           "assessments",
					"candidate.name":  "candidates",
					"candidate.email": "candidates",
				}
				d1 := data.NewDisplay("id")
				d2 := data.NewDisplay("title")
				d3 := data.NewDisplay("candidate.name", "candidate_name")
				d4 := data.NewDisplay("candidate.email", "candidate_email")
				q.Displays = []*data.Display{d1, d2, d3, d4}
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "assessments",
							Field: "candidate_id",
						},
						Foreigner: Member{
							Table: "candidates",
							Field: "id",
						},
						Type: JoinTypeInner,
					},
				}
				q.Limit = 5
				q.Offset = 0
				return q
			},
			expected:    "SELECT `assessments`.`id`, `assessments`.`title`, `candidates`.`name` AS candidate_name, `candidates`.`email` AS candidate_email FROM `assessments` INNER JOIN `candidates` ON `assessments`.`candidate_id` = `candidates`.`id` LIMIT 5 OFFSET 0",
			description: "Should generate SQL with displays and JOIN",
		},
		{
			name: "query with multiple joins and sort",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("orders")
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "orders",
							Field: "user_id",
						},
						Foreigner: Member{
							Table: "users",
							Field: "id",
							Alias: "u",
						},
						Type: JoinTypeInner,
					},
					{
						Owner: Member{
							Table: "orders",
							Field: "product_id",
						},
						Foreigner: Member{
							Table: "products",
							Field: "id",
							Alias: "p",
						},
						Type: JoinTypeLeft,
					},
				}
				s, _ := data.NewSortDesc("created_at")
				q.Sorts = []*data.Sort{s}
				q.Limit = 20
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM `orders` INNER JOIN `users` AS `u` ON `orders`.`user_id` = `u`.`id` LEFT JOIN `products` AS `p` ON `orders`.`product_id` = `p`.`id` ORDER BY `orders`.`created_at` DESC LIMIT 20 OFFSET 0",
			description: "Should generate SQL with multiple JOINs and sorting",
		},
		{
			name: "postgres query with join",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Flavor = FlavorPostgres
				q.Joins = []Join{
					{
						Owner: Member{
							Table: "users",
							Field: "id",
						},
						Foreigner: Member{
							Table: "profiles",
							Field: "user_id",
						},
						Type: JoinTypeLeft,
					},
				}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM \"users\" LEFT JOIN \"profiles\" ON \"users\".\"id\" = \"profiles\".\"user_id\" LIMIT 10 OFFSET 0",
			description: "Should generate PostgreSQL SQL with JOIN",
		},
		{
			name: "query without joins",
			setup: func() *QueryBuilder {
				q := NewSqlQuery("users")
				q.Joins = []Join{}
				q.Limit = 10
				q.Offset = 0
				return q
			},
			expected:    "SELECT * FROM `users` LIMIT 10 OFFSET 0",
			description: "Should generate SQL without JOIN when no joins specified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := tt.setup()
			result := q.GetSql()

			if result != tt.expected {
				t.Errorf("%s\nGot:      %q\nExpected: %q", tt.description, result, tt.expected)
			}
		})
	}
}

// TestGetParamsAsInterface tests the GetParamsAsInterface method
func TestGetParamsAsInterface(t *testing.T) {
	t.Run("returns parameters as map[string]interface{}", func(t *testing.T) {
		q := NewSqlQuery("users")

		// Create criterion using helper
		criterion, _ := data.NewStringCriterion("status", "eq", "active")

		// Create filter with correct structure
		filter := data.NewFilter()
		filter.Criteria = []data.Criterion{criterion}

		q.Filters = []*data.Filter{filter}
		q.Limit = 100
		q.Offset = 10

		// Build the query to populate parameters
		_ = q.GetSql()

		// Get parameters as interface
		params := q.GetParamsAsInterface()

		// Verify it's not nil
		if params == nil {
			t.Fatal("GetParamsAsInterface() returned nil")
		}

		// Verify it contains the expected parameters
		if len(params) == 0 {
			t.Error("GetParamsAsInterface() returned empty map, expected parameters")
		}

		// Verify the type is map[string]interface{}
		var _ map[string]interface{} = params
	})

	t.Run("returns nil for nil Parameters", func(t *testing.T) {
		q := NewSqlQuery("users")
		q.Parameters = nil

		params := q.GetParamsAsInterface()

		if params != nil {
			t.Errorf("GetParamsAsInterface() returned %v for nil Parameters, want nil", params)
		}
	})

	t.Run("returns empty map for empty Parameters", func(t *testing.T) {
		q := NewSqlQuery("users")
		q.Parameters = map[string]string{}

		params := q.GetParamsAsInterface()

		if params == nil {
			t.Fatal("GetParamsAsInterface() returned nil for empty Parameters")
		}

		if len(params) != 0 {
			t.Errorf("GetParamsAsInterface() returned map with %d entries, want 0", len(params))
		}
	})

	t.Run("preserves parameter values", func(t *testing.T) {
		q := NewSqlQuery("users")
		q.Parameters = map[string]string{
			"filter_0_value": "active",
			"filter_1_value": "2024-01-01",
			"limit":          "100",
		}

		params := q.GetParamsAsInterface()

		// Verify all values are preserved
		if params["filter_0_value"] != "active" {
			t.Errorf("GetParamsAsInterface()[filter_0_value] = %v, want 'active'", params["filter_0_value"])
		}
		if params["filter_1_value"] != "2024-01-01" {
			t.Errorf("GetParamsAsInterface()[filter_1_value] = %v, want '2024-01-01'", params["filter_1_value"])
		}
		if params["limit"] != "100" {
			t.Errorf("GetParamsAsInterface()[limit] = %v, want '100'", params["limit"])
		}
	})
}
