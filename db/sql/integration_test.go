//go:build integration
// +build integration

package sql

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"

	"github.com/endor42/common-go/data"
)

var (
	mysqlDB    *sql.DB
	postgresDB *sql.DB
)

// substituteNamedParameters replaces named parameters in SQL with their values
// WARNING: This is only safe for testing with controlled data. DO NOT use in production!
// For production, use sqlx.NamedQuery or similar libraries that properly handle parameters.
func substituteNamedParameters(sqlQuery string, parameters map[string]string) string {
	result := sqlQuery
	for key, value := range parameters {
		// Replace :key with 'value' (quoted for SQL)
		result = strings.ReplaceAll(result, ":"+key, "'"+value+"'")
	}
	return result
}

// TestMain sets up the database connections for integration tests
func TestMain(m *testing.M) {
	var err error

	// Wait for databases to be ready
	time.Sleep(2 * time.Second)

	// Connect to MySQL
	mysqlDSN := "testuser:testpass@tcp(localhost:13306)/testdb?parseTime=true"
	mysqlDB, err = sql.Open("mysql", mysqlDSN)
	if err != nil {
		fmt.Printf("Failed to connect to MySQL: %v\n", err)
		os.Exit(1)
	}
	defer mysqlDB.Close()

	// Test MySQL connection
	if err = mysqlDB.Ping(); err != nil {
		fmt.Printf("Failed to ping MySQL: %v\n", err)
		os.Exit(1)
	}

	// Connect to PostgreSQL
	postgresDSN := "host=localhost port=15432 user=testuser password=testpass dbname=testdb sslmode=disable"
	postgresDB, err = sql.Open("postgres", postgresDSN)
	if err != nil {
		fmt.Printf("Failed to connect to PostgreSQL: %v\n", err)
		os.Exit(1)
	}
	defer postgresDB.Close()

	// Test PostgreSQL connection
	if err = postgresDB.Ping(); err != nil {
		fmt.Printf("Failed to ping PostgreSQL: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	os.Exit(code)
}

// TestMySQLSimpleSelect tests a simple SELECT query against MySQL
func TestMySQLSimpleSelect(t *testing.T) {
	q := NewSqlQuery("users")
	q.Flavor = FlavorMysql
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM `users` LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestPostgreSQLSimpleSelect tests a simple SELECT query against PostgreSQL
func TestPostgreSQLSimpleSelect(t *testing.T) {
	q := NewSqlQuery("users")
	q.Flavor = FlavorPostgres
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM \"users\" LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := postgresDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestMySQLWithDisplays tests SELECT with field aliasing against MySQL
func TestMySQLWithDisplays(t *testing.T) {
	q := NewSqlQuery("candidates")
	q.Flavor = FlavorMysql
	q.FieldMap = map[string]string{
		"id":                  "candidates",
		"candidate.firstName": "candidates",
		"candidate.lastName":  "candidates",
	}

	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("candidate.firstName", "fName")
	d3 := data.NewDisplay("candidate.lastName", "lName")
	q.Displays = []*data.Display{d1, d2, d3}
	q.Limit = 3
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT `candidates`.`id`, `candidates`.`firstName` AS fName, `candidates`.`lastName` AS lName FROM `candidates` LIMIT 3 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int
		var firstName, lastName string
		if err := rows.Scan(&id, &firstName, &lastName); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++
	}

	if count != 3 {
		t.Errorf("Expected 3 rows, got %d", count)
	}
}

// TestPostgreSQLWithDisplays tests SELECT with field aliasing against PostgreSQL
func TestPostgreSQLWithDisplays(t *testing.T) {
	q := NewSqlQuery("candidates")
	q.Flavor = FlavorPostgres
	q.FieldMap = map[string]string{
		"id":                  "candidates",
		"candidate.firstName": "candidates",
		"candidate.lastName":  "candidates",
	}

	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("candidate.firstName", "fName")
	d3 := data.NewDisplay("candidate.lastName", "lName")
	q.Displays = []*data.Display{d1, d2, d3}
	q.Limit = 3
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT \"candidates\".\"id\", \"candidates\".\"firstName\" AS fName, \"candidates\".\"lastName\" AS lName FROM \"candidates\" LIMIT 3 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := postgresDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int
		var firstName, lastName string
		if err := rows.Scan(&id, &firstName, &lastName); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++
	}

	if count != 3 {
		t.Errorf("Expected 3 rows, got %d", count)
	}
}

// TestMySQLWithLimitOffset tests LIMIT and OFFSET against MySQL
func TestMySQLWithLimitOffset(t *testing.T) {
	tests := []struct {
		name          string
		limit         int
		offset        int
		expectedCount int
	}{
		{"first page", 2, 0, 2},
		{"second page", 2, 2, 2},
		{"third page", 2, 4, 1},
		{"large offset", 10, 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewSqlQuery("users")
			q.Flavor = FlavorMysql
			q.Limit = tt.limit
			q.Offset = tt.offset

			sqlQuery := q.GetSql()

			rows, err := mysqlDB.Query(sqlQuery)
			if err != nil {
				t.Fatalf("Failed to execute query: %v", err)
			}
			defer rows.Close()

			count := 0
			for rows.Next() {
				count++
			}

			if count != tt.expectedCount {
				t.Errorf("Expected %d rows, got %d", tt.expectedCount, count)
			}
		})
	}
}

// TestMySQLPaginationWithDataVerification tests LIMIT and OFFSET with actual data verification
// This ensures that pagination returns the correct rows in the correct order
func TestMySQLPaginationWithDataVerification(t *testing.T) {
	// Test data in mysql_init.sql has 5 users:
	// 1. John Doe, john@example.com
	// 2. Jane Smith, jane@example.com
	// 3. Bob Johnson, bob@example.com
	// 4. Alice Williams, alice@example.com
	// 5. Charlie Brown, charlie@example.com

	tests := []struct {
		name           string
		limit          int
		offset         int
		expectedNames  []string
		expectedEmails []string
	}{
		{
			name:           "first page - LIMIT 2",
			limit:          2,
			offset:         0,
			expectedNames:  []string{"John Doe", "Jane Smith"},
			expectedEmails: []string{"john@example.com", "jane@example.com"},
		},
		{
			name:           "second page - LIMIT 2 OFFSET 2",
			limit:          2,
			offset:         2,
			expectedNames:  []string{"Bob Johnson", "Alice Williams"},
			expectedEmails: []string{"bob@example.com", "alice@example.com"},
		},
		{
			name:           "third page - LIMIT 2 OFFSET 4",
			limit:          2,
			offset:         4,
			expectedNames:  []string{"Charlie Brown"},
			expectedEmails: []string{"charlie@example.com"},
		},
		{
			name:           "single row - LIMIT 1 OFFSET 2",
			limit:          1,
			offset:         2,
			expectedNames:  []string{"Bob Johnson"},
			expectedEmails: []string{"bob@example.com"},
		},
		{
			name:           "middle rows - LIMIT 3 OFFSET 1",
			limit:          3,
			offset:         1,
			expectedNames:  []string{"Jane Smith", "Bob Johnson", "Alice Williams"},
			expectedEmails: []string{"jane@example.com", "bob@example.com", "alice@example.com"},
		},
		{
			name:           "all rows - LIMIT 10 OFFSET 0",
			limit:          10,
			offset:         0,
			expectedNames:  []string{"John Doe", "Jane Smith", "Bob Johnson", "Alice Williams", "Charlie Brown"},
			expectedEmails: []string{"john@example.com", "jane@example.com", "bob@example.com", "alice@example.com", "charlie@example.com"},
		},
		{
			name:           "beyond data - LIMIT 2 OFFSET 10",
			limit:          2,
			offset:         10,
			expectedNames:  []string{},
			expectedEmails: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build query with specific fields and ordering by id to ensure consistent results
			displays := []*data.Display{
				{Field: "id", Alias: ""},
				{Field: "name", Alias: ""},
				{Field: "email", Alias: ""},
			}

			sort := &data.Sort{Field: "id", Direction: "ASC"}

			q := &QueryBuilder{
				Flavor:   FlavorMysql,
				Table:    "users",
				Displays: displays,
				Sorts:    []*data.Sort{sort},
				Limit:    tt.limit,
				Offset:   tt.offset,
			}

			sqlQuery := q.GetSql()

			rows, err := mysqlDB.Query(sqlQuery)
			if err != nil {
				t.Fatalf("Failed to execute query: %v\nSQL: %s", err, sqlQuery)
			}
			defer rows.Close()

			var actualNames []string
			var actualEmails []string

			for rows.Next() {
				var id int
				var name, email string
				err := rows.Scan(&id, &name, &email)
				if err != nil {
					t.Fatalf("Failed to scan row: %v", err)
				}
				actualNames = append(actualNames, name)
				actualEmails = append(actualEmails, email)
			}

			// Verify count
			if len(actualNames) != len(tt.expectedNames) {
				t.Errorf("Expected %d rows, got %d", len(tt.expectedNames), len(actualNames))
			}

			// Verify names
			for i, expectedName := range tt.expectedNames {
				if i >= len(actualNames) {
					t.Errorf("Missing row %d: expected name %q", i, expectedName)
					continue
				}
				if actualNames[i] != expectedName {
					t.Errorf("Row %d: expected name %q, got %q", i, expectedName, actualNames[i])
				}
			}

			// Verify emails
			for i, expectedEmail := range tt.expectedEmails {
				if i >= len(actualEmails) {
					t.Errorf("Missing row %d: expected email %q", i, expectedEmail)
					continue
				}
				if actualEmails[i] != expectedEmail {
					t.Errorf("Row %d: expected email %q, got %q", i, expectedEmail, actualEmails[i])
				}
			}
		})
	}
}

// TestMySQLPaginationWithReverseOrdering tests LIMIT and OFFSET with DESC ordering
// This ensures that pagination works correctly in reverse order
func TestMySQLPaginationWithReverseOrdering(t *testing.T) {
	// Test data in reverse order (ORDER BY id DESC):
	// 1. Charlie Brown, charlie@example.com (id=5)
	// 2. Alice Williams, alice@example.com (id=4)
	// 3. Bob Johnson, bob@example.com (id=3)
	// 4. Jane Smith, jane@example.com (id=2)
	// 5. John Doe, john@example.com (id=1)

	tests := []struct {
		name           string
		limit          int
		offset         int
		expectedNames  []string
		expectedEmails []string
	}{
		{
			name:           "first page DESC - LIMIT 2",
			limit:          2,
			offset:         0,
			expectedNames:  []string{"Charlie Brown", "Alice Williams"},
			expectedEmails: []string{"charlie@example.com", "alice@example.com"},
		},
		{
			name:           "second page DESC - LIMIT 2 OFFSET 2",
			limit:          2,
			offset:         2,
			expectedNames:  []string{"Bob Johnson", "Jane Smith"},
			expectedEmails: []string{"bob@example.com", "jane@example.com"},
		},
		{
			name:           "third page DESC - LIMIT 2 OFFSET 4",
			limit:          2,
			offset:         4,
			expectedNames:  []string{"John Doe"},
			expectedEmails: []string{"john@example.com"},
		},
		{
			name:           "single row DESC - LIMIT 1 OFFSET 2",
			limit:          1,
			offset:         2,
			expectedNames:  []string{"Bob Johnson"},
			expectedEmails: []string{"bob@example.com"},
		},
		{
			name:           "middle rows DESC - LIMIT 3 OFFSET 1",
			limit:          3,
			offset:         1,
			expectedNames:  []string{"Alice Williams", "Bob Johnson", "Jane Smith"},
			expectedEmails: []string{"alice@example.com", "bob@example.com", "jane@example.com"},
		},
		{
			name:           "all rows DESC - LIMIT 10 OFFSET 0",
			limit:          10,
			offset:         0,
			expectedNames:  []string{"Charlie Brown", "Alice Williams", "Bob Johnson", "Jane Smith", "John Doe"},
			expectedEmails: []string{"charlie@example.com", "alice@example.com", "bob@example.com", "jane@example.com", "john@example.com"},
		},
		{
			name:           "beyond data DESC - LIMIT 2 OFFSET 10",
			limit:          2,
			offset:         10,
			expectedNames:  []string{},
			expectedEmails: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Build query with DESC ordering
			displays := []*data.Display{
				{Field: "id", Alias: ""},
				{Field: "name", Alias: ""},
				{Field: "email", Alias: ""},
			}

			sort := &data.Sort{Field: "id", Direction: "DESC"}

			q := &QueryBuilder{
				Flavor:   FlavorMysql,
				Table:    "users",
				Displays: displays,
				Sorts:    []*data.Sort{sort},
				Limit:    tt.limit,
				Offset:   tt.offset,
			}

			sqlQuery := q.GetSql()

			rows, err := mysqlDB.Query(sqlQuery)
			if err != nil {
				t.Fatalf("Failed to execute query: %v\nSQL: %s", err, sqlQuery)
			}
			defer rows.Close()

			var actualNames []string
			var actualEmails []string

			for rows.Next() {
				var id int
				var name, email string
				err := rows.Scan(&id, &name, &email)
				if err != nil {
					t.Fatalf("Failed to scan row: %v", err)
				}
				actualNames = append(actualNames, name)
				actualEmails = append(actualEmails, email)
			}

			// Verify count
			if len(actualNames) != len(tt.expectedNames) {
				t.Errorf("Expected %d rows, got %d", len(tt.expectedNames), len(actualNames))
			}

			// Verify names
			for i, expectedName := range tt.expectedNames {
				if i >= len(actualNames) {
					t.Errorf("Missing row %d: expected name %q", i, expectedName)
					continue
				}
				if actualNames[i] != expectedName {
					t.Errorf("Row %d: expected name %q, got %q", i, expectedName, actualNames[i])
				}
			}

			// Verify emails
			for i, expectedEmail := range tt.expectedEmails {
				if i >= len(actualEmails) {
					t.Errorf("Missing row %d: expected email %q", i, expectedEmail)
					continue
				}
				if actualEmails[i] != expectedEmail {
					t.Errorf("Row %d: expected email %q, got %q", i, expectedEmail, actualEmails[i])
				}
			}
		})
	}
}

// TestPostgreSQLWithLimitOffset tests LIMIT and OFFSET against PostgreSQL
func TestPostgreSQLWithLimitOffset(t *testing.T) {
	tests := []struct {
		name          string
		limit         int
		offset        int
		expectedCount int
	}{
		{"first page", 2, 0, 2},
		{"second page", 2, 2, 2},
		{"third page", 2, 4, 1},
		{"large offset", 10, 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewSqlQuery("users")
			q.Flavor = FlavorPostgres
			q.Limit = tt.limit
			q.Offset = tt.offset

			sqlQuery := q.GetSql()

			rows, err := postgresDB.Query(sqlQuery)
			if err != nil {
				t.Fatalf("Failed to execute query: %v", err)
			}
			defer rows.Close()

			count := 0
			for rows.Next() {
				count++
			}

			if count != tt.expectedCount {
				t.Errorf("Expected %d rows, got %d", tt.expectedCount, count)
			}
		})
	}
}

// TestMySQLComplexQuery tests a more complex query with multiple tables
func TestMySQLComplexQuery(t *testing.T) {
	q := NewSqlQuery("assessments")
	q.Flavor = FlavorMysql
	q.FieldMap = map[string]string{
		"id":              "assessments",
		"title":           "assessments",
		"candidate.id":    "candidates",
		"candidate.email": "candidates",
	}

	d1 := data.NewDisplay("id", "assessment_id")
	d2 := data.NewDisplay("title")
	d3 := data.NewDisplay("candidate.id", "candidate_id")
	d4 := data.NewDisplay("candidate.email", "email")
	q.Displays = []*data.Display{d1, d2, d3, d4}
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT `assessments`.`id` AS assessment_id, `assessments`.`title`, `candidates`.`id` AS candidate_id, `candidates`.`email` AS email FROM `assessments` LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Note: This query won't actually work without a JOIN, but we're testing SQL generation
	// In real usage, the WHERE clause would handle the join logic
}

// TestMySQLWithSort tests ORDER BY clause against MySQL
func TestMySQLWithSort(t *testing.T) {
	q := NewSqlQuery("users")
	q.Flavor = FlavorMysql
	s, _ := data.NewSort("name")
	q.Sorts = []*data.Sort{s}
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM `users` ORDER BY `users`.`name` ASC LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results are sorted
	var previousName string
	count := 0
	for rows.Next() {
		var id, age int
		var name, email string
		var createdAt []byte
		if err := rows.Scan(&id, &name, &email, &age, &createdAt); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Check that names are in ascending order
		if count > 0 && name < previousName {
			t.Errorf("Results not sorted correctly: %q should come before %q", previousName, name)
		}
		previousName = name
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestPostgreSQLWithSort tests ORDER BY clause against PostgreSQL
func TestPostgreSQLWithSort(t *testing.T) {
	q := NewSqlQuery("users")
	q.Flavor = FlavorPostgres
	s, _ := data.NewSortDesc("age")
	q.Sorts = []*data.Sort{s}
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM \"users\" ORDER BY \"users\".\"age\" DESC LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := postgresDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results are sorted in descending order
	var previousAge int = 999 // Start with a high number
	count := 0
	for rows.Next() {
		var id int
		var age *int
		var name, email string
		var createdAt []byte
		if err := rows.Scan(&id, &name, &email, &age, &createdAt); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Check that ages are in descending order
		if age != nil {
			if *age > previousAge {
				t.Errorf("Results not sorted correctly: %d should come before %d", previousAge, *age)
			}
			previousAge = *age
		}
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestMySQLWithMultipleSorts tests multiple ORDER BY fields against MySQL
func TestMySQLWithMultipleSorts(t *testing.T) {
	q := NewSqlQuery("candidates")
	q.Flavor = FlavorMysql
	q.FieldMap = map[string]string{
		"candidate.firstName": "candidates",
		"candidate.lastName":  "candidates",
	}

	d1 := data.NewDisplay("candidate.firstName", "fName")
	d2 := data.NewDisplay("candidate.lastName", "lName")
	q.Displays = []*data.Display{d1, d2}

	s1, _ := data.NewSort("candidate.lastName")
	s2, _ := data.NewSort("candidate.firstName")
	q.Sorts = []*data.Sort{s1, s2}
	q.Limit = 10
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT `candidates`.`firstName` AS fName, `candidates`.`lastName` AS lName FROM `candidates` ORDER BY `candidates`.`lastName` ASC, `candidates`.`firstName` ASC LIMIT 10 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results are sorted by lastName, then firstName
	var previousLastName, previousFirstName string
	count := 0
	for rows.Next() {
		var firstName, lastName string
		if err := rows.Scan(&firstName, &lastName); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Check sorting order
		if count > 0 {
			if lastName < previousLastName {
				t.Errorf("Results not sorted by lastName: %q should come before %q", previousLastName, lastName)
			} else if lastName == previousLastName && firstName < previousFirstName {
				t.Errorf("Results not sorted by firstName within same lastName: %q should come before %q", previousFirstName, firstName)
			}
		}
		previousLastName = lastName
		previousFirstName = firstName
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestMySQLWithJoin tests JOIN clause against MySQL
func TestMySQLWithJoin(t *testing.T) {
	q := NewSqlQuery("assessments")
	q.Flavor = FlavorMysql
	q.FieldMap = map[string]string{
		"id":                  "assessments",
		"title":               "assessments",
		"score":               "assessments",
		"candidate.firstName": "candidates",
		"candidate.email":     "candidates",
	}

	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("title")
	d3 := data.NewDisplay("score")
	d4 := data.NewDisplay("candidate.firstName", "candidate_name")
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

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT `assessments`.`id`, `assessments`.`title`, `assessments`.`score`, `candidates`.`firstName` AS candidate_name FROM `assessments` INNER JOIN `candidates` ON `assessments`.`candidate_id` = `candidates`.`id` LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results
	count := 0
	for rows.Next() {
		var id, score int
		var title, candidateName string
		if err := rows.Scan(&id, &title, &score, &candidateName); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Verify we got data from both tables
		if title == "" || candidateName == "" {
			t.Errorf("Missing data from joined tables: title=%q, candidateName=%q", title, candidateName)
		}
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestPostgreSQLWithJoin tests JOIN clause against PostgreSQL
func TestPostgreSQLWithJoin(t *testing.T) {
	q := NewSqlQuery("assessments")
	q.Flavor = FlavorPostgres
	q.FieldMap = map[string]string{
		"id":              "assessments",
		"title":           "assessments",
		"candidate.email": "candidates",
	}

	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("title")
	d3 := data.NewDisplay("candidate.email", "candidate_email")
	q.Displays = []*data.Display{d1, d2, d3}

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
			Type: JoinTypeLeft,
		},
	}

	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT \"assessments\".\"id\", \"assessments\".\"title\", \"candidates\".\"email\" AS candidate_email FROM \"assessments\" LEFT JOIN \"candidates\" ON \"assessments\".\"candidate_id\" = \"candidates\".\"id\" LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := postgresDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results
	count := 0
	for rows.Next() {
		var id int
		var title, candidateEmail string
		if err := rows.Scan(&id, &title, &candidateEmail); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Verify we got data from both tables
		if title == "" || candidateEmail == "" {
			t.Errorf("Missing data from joined tables: title=%q, candidateEmail=%q", title, candidateEmail)
		}
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestMySQLWithMultipleJoins tests multiple JOIN clauses against MySQL
func TestMySQLWithMultipleJoins(t *testing.T) {
	q := NewSqlQuery("assessments")
	q.Flavor = FlavorMysql
	q.FieldMap = map[string]string{
		"id":                  "assessments",
		"title":               "assessments",
		"candidate.firstName": "candidates",
		"candidate.lastName":  "candidates",
	}

	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("title")
	d3 := data.NewDisplay("candidate.firstName", "first_name")
	d4 := data.NewDisplay("candidate.lastName", "last_name")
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

	s, _ := data.NewSort("candidate.lastName")
	q.Sorts = []*data.Sort{s}
	q.Limit = 5
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT `assessments`.`id`, `assessments`.`title`, `candidates`.`firstName` AS first_name, `candidates`.`lastName` AS last_name FROM `assessments` INNER JOIN `candidates` ON `assessments`.`candidate_id` = `candidates`.`id` ORDER BY `candidates`.`lastName` ASC LIMIT 5 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	// Verify results are sorted
	var previousLastName string
	count := 0
	for rows.Next() {
		var id int
		var title, firstName, lastName string
		if err := rows.Scan(&id, &title, &firstName, &lastName); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}

		// Check that last names are in ascending order
		if count > 0 && lastName < previousLastName {
			t.Errorf("Results not sorted correctly: %q should come before %q", previousLastName, lastName)
		}
		previousLastName = lastName
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 rows, got %d", count)
	}
}

// TestMySQLFetchAllCustomers tests fetching all customers with limit 50 and offset 0
func TestMySQLFetchAllCustomers(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.Limit = 50
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM `customers` LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := mysqlDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	// We have 40 customers in total (20 in Amsterdam/Rotterdam, 20 in other cities)
	if count != 40 {
		t.Errorf("Expected 40 customers, got %d", count)
	}
}

// TestPostgreSQLFetchAllCustomers tests fetching all customers with limit 50 and offset 0
func TestPostgreSQLFetchAllCustomers(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorPostgres
	q.Limit = 50
	q.Offset = 0

	sqlQuery := q.GetSql()
	expectedSQL := "SELECT * FROM \"customers\" LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute the query
	rows, err := postgresDB.Query(sqlQuery)
	if err != nil {
		t.Fatalf("Failed to execute query: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	// We have 40 customers in total (20 in Amsterdam/Rotterdam, 20 in other cities)
	if count != 40 {
		t.Errorf("Expected 40 customers, got %d", count)
	}
}

// TestMySQLWithFiltersActiveCustomersWithHighAssets tests filtering active customers with assets > 100000
// This test will help us wire the query builder to the filter system
// Filter: AND-is_active-eq-value-true, AND-assets-gt-value-100000
func TestMySQLWithFiltersActiveCustomersWithHighAssets(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.Limit = 50
	q.Offset = 0

	// Create filter for active customers with assets > 100000
	// Note: is_active is BOOLEAN in MySQL, stored as TINYINT(1) with values 0 or 1
	filter := data.NewFilter() // AND logic by default
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
	assetsCriterion, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "100000")
	filter.Criteria = []data.Criterion{isActiveCriterion, assetsCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()
	// Expected SQL with WHERE clause
	// BuildFilterSql adds CAST for type safety and parentheses for grouping
	// Note: is_active uses DECIMAL cast because we're comparing with "1" (numeric value)
	expectedSQL := "SELECT * FROM `customers` WHERE (CAST(`customers`.`is_active` AS DECIMAL(65,0)) =  CAST(:filter_0_criterion_0_is_active AS DECIMAL(65,0)) AND CAST(`customers`.`assets` AS DECIMAL(65,0)) > CAST(:filter_0_criterion_1_assets AS DECIMAL(65,0))) LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute query and verify results
	// Expected customers with is_active=TRUE and assets > 100000:
	// From Amsterdam/Rotterdam (20 customers):
	//   CUS01 (125000), CUS03 (250000), CUS07 (310000), CUS12 (145000), CUS15 (420000), CUS17 (195000)
	// From other cities (20 customers):
	//   CUS21 (112000), CUS22 (178000), CUS25 (285000), CUS27 (135000),
	//   CUS31 (245000), CUS35 (125000), CUS37 (198000), CUS39 (156000)
	//   Note: CUS30 has 105000 but is INACTIVE, so excluded
	// Total expected: 14 customers

	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(sqlQuery, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	if count != 14 {
		t.Errorf("Expected 14 active customers with assets > 100000, got %d\nSQL: %s", count, execSQL)
	}
}

// TestPostgreSQLWithFiltersActiveCustomersWithHighAssets tests filtering active customers with assets > 100000
// This test will help us wire the query builder to the filter system
// Filter: AND-is_active-eq-value-true, AND-assets-gt-value-100000
func TestPostgreSQLWithFiltersActiveCustomersWithHighAssets(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorPostgres
	q.Limit = 50
	q.Offset = 0

	// Create filter for active customers with assets > 100000
	// Note: is_active is BOOLEAN in PostgreSQL, stored as true/false
	// PostgreSQL requires 'true' for boolean comparison (cannot cast BOOLEAN to DECIMAL)
	filter := data.NewFilter() // AND logic by default
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")
	assetsCriterion, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "100000")
	filter.Criteria = []data.Criterion{isActiveCriterion, assetsCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()
	// Expected SQL with WHERE clause
	// BuildFilterSql adds CAST for type safety and parentheses for grouping
	// Note: PostgreSQL uses TEXT for string casts (not CHAR which truncates to CHAR(1))
	expectedSQL := "SELECT * FROM \"customers\" WHERE (CAST(\"customers\".\"is_active\" AS TEXT) =  CAST(:filter_0_criterion_0_is_active AS TEXT) AND CAST(\"customers\".\"assets\" AS DECIMAL(65,0)) > CAST(:filter_0_criterion_1_assets AS DECIMAL(65,0))) LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute query and verify results
	// Expected: 14 active customers with assets > 100000 (same as MySQL test)

	// Substitute named parameters for PostgreSQL execution
	execSQL := substituteNamedParameters(sqlQuery, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := postgresDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		count++
	}

	if count != 14 {
		t.Errorf("Expected 14 active customers with assets > 100000, got %d\nSQL: %s", count, execSQL)
	}
}

// TestMySQLWithJoinAndFilters tests JOIN with multiple filters and field mapping
// Scenario: Select customers and cities (INNER JOIN) where:
//   - Customer bio includes "oper" (case-insensitive contains)
//     Note: "oper" appears in "developer" and "operator"
//   - Customer resides in Rotterdam
//   - Customer is active
//
// Expected: 4 customers (CUS16, CUS17, CUS18, CUS20)
//   - CUS19 is excluded because is_active = FALSE
//
// Also uses field mapping to alias date_of_birth as dob
func TestMySQLWithJoinAndFilters(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.Limit = 50
	q.Offset = 0

	// Set up field mapping
	// Map fields to their tables
	q.FieldMap = map[string]string{
		"id":                     "customers",
		"first_name":             "customers",
		"last_name":              "customers",
		"email":                  "customers",
		"date_of_birth":          "customers",
		"is_active":              "customers",
		"city_id":                "customers",
		"cities.name":            "cities",
		"bio":                    "customers_profiles",
		"customers_profiles.bio": "customers_profiles",
	}

	// Set up displays to select specific fields
	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("first_name")
	d3 := data.NewDisplay("last_name")
	d4 := data.NewDisplay("date_of_birth", "dob")     // Alias date_of_birth as dob
	d5 := data.NewDisplay("cities.name", "city_name") // Alias cities.name as city_name
	d6 := data.NewDisplay("bio")
	q.Displays = []*data.Display{d1, d2, d3, d4, d5, d6}

	// Set up JOINs
	// Join customers with cities
	joinCities := NewJoin("customers", "city_id", "cities", "id")
	// Join customers with customers_profiles
	joinProfiles := NewJoin("customers", "id", "customers_profiles", "customer_id")
	q.Joins = []Join{joinCities, joinProfiles}

	// Create filters
	filter := data.NewFilter() // AND logic by default

	// Filter 1: bio contains "oper" (case-insensitive)
	bioCriterion, _ := data.NewStringCriterion("bio", data.CriterionOpInci, "oper")

	// Filter 2: cities.name equals "Rotterdam"
	cityCriterion, _ := data.NewStringCriterion("cities.name", data.CriterionOpEq, "Rotterdam")

	// Filter 3: is_active equals 1 (MySQL stores BOOLEAN as TINYINT(1))
	activeCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")

	filter.Criteria = []data.Criterion{bioCriterion, cityCriterion, activeCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()

	// Expected SQL with JOINs and WHERE clause
	// BuildFilterSql adds CAST for type safety, LOWER for case-insensitive comparison, and CONCAT for LIKE patterns
	expectedSQL := "SELECT `customers`.`id`, `customers`.`first_name`, `customers`.`last_name`, `customers`.`date_of_birth` AS dob, `cities`.`name` AS city_name, `customers_profiles`.`bio`" +
		" FROM `customers`" +
		" INNER JOIN `cities` ON `customers`.`city_id` = `cities`.`id`" +
		" INNER JOIN `customers_profiles` ON `customers`.`id` = `customers_profiles`.`customer_id`" +
		" WHERE (LOWER(CAST(`customers_profiles`.`bio` AS CHAR)) LIKE  LOWER(CONCAT('%', CAST(:filter_0_criterion_0_bio AS CHAR), '%'))" +
		" AND CAST(`cities`.`name` AS CHAR) =  CAST(:filter_0_criterion_1_cities.name AS CHAR)" +
		" AND CAST(`customers`.`is_active` AS DECIMAL(65,0)) =  CAST(:filter_0_criterion_2_is_active AS DECIMAL(65,0)))" +
		" LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute query and verify results
	// Expected: 4 customers (all active Rotterdam residents with "oper" in bio)
	// - CUS16 - Lars van Leeuwen: "Backend developer..." (contains "oper")
	// - CUS17 - Sanne Dekker: "Site reliability operator..." (contains "oper")
	// - CUS18 - Thijs Brouwer: "Embedded systems developer..." (contains "oper")
	// - CUS20 - Sem de Wit: "Cloud developer..." (contains "oper")
	// Note: CUS19 (Lotte Vermeer) is excluded because is_active = FALSE

	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(sqlQuery, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	expectedCustomers := map[string]bool{
		"CUS16": false, // Lars van Leeuwen
		"CUS17": false, // Sanne Dekker
		"CUS18": false, // Thijs Brouwer
		"CUS20": false, // Sem de Wit
	}

	count := 0
	var customerID, firstName, lastName, dob, cityName, bio string
	for rows.Next() {
		err := rows.Scan(&customerID, &firstName, &lastName, &dob, &cityName, &bio)
		if err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		// Verify the result is one of the expected customers
		if _, ok := expectedCustomers[customerID]; !ok {
			t.Errorf("Unexpected customer: %s", customerID)
		} else {
			expectedCustomers[customerID] = true
			t.Logf("✓ Found expected customer: %s - %s %s (city: %s)", customerID, firstName, lastName, cityName)
		}

		// Verify common criteria
		if cityName != "Rotterdam" {
			t.Errorf("Expected city 'Rotterdam', got %s for customer %s", cityName, customerID)
		}
		if !strings.Contains(strings.ToLower(bio), "oper") {
			t.Errorf("Expected bio to contain 'oper', got: %s for customer %s", bio, customerID)
		}
	}

	if count != 4 {
		t.Errorf("Expected 4 customers matching criteria, got %d\nSQL: %s", count, execSQL)
	}

	// Verify all expected customers were found
	for custID, found := range expectedCustomers {
		if !found {
			t.Errorf("Expected customer %s was not found in results", custID)
		}
	}
}

// TestPostgreSQLWithJoinAndFilters tests JOIN with multiple filters and field mapping
// Scenario: Select customers and cities (INNER JOIN) where:
//   - Customer bio includes "oper" (case-insensitive contains)
//     Note: "oper" appears in "developer" and "operator"
//   - Customer resides in Rotterdam
//   - Customer is active
//
// Expected: 4 customers (CUS16, CUS17, CUS18, CUS20)
//   - CUS19 is excluded because is_active = FALSE
//
// Also uses field mapping to alias date_of_birth as dob
func TestPostgreSQLWithJoinAndFilters(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorPostgres
	q.Limit = 50
	q.Offset = 0

	// Set up field mapping
	q.FieldMap = map[string]string{
		"id":                     "customers",
		"first_name":             "customers",
		"last_name":              "customers",
		"email":                  "customers",
		"date_of_birth":          "customers",
		"is_active":              "customers",
		"city_id":                "customers",
		"cities.name":            "cities",
		"bio":                    "customers_profiles",
		"customers_profiles.bio": "customers_profiles",
	}

	// Set up displays to select specific fields
	d1 := data.NewDisplay("id")
	d2 := data.NewDisplay("first_name")
	d3 := data.NewDisplay("last_name")
	d4 := data.NewDisplay("date_of_birth", "dob")     // Alias date_of_birth as dob
	d5 := data.NewDisplay("cities.name", "city_name") // Alias cities.name as city_name
	d6 := data.NewDisplay("bio")
	q.Displays = []*data.Display{d1, d2, d3, d4, d5, d6}

	// Set up JOINs
	joinCities := NewJoin("customers", "city_id", "cities", "id")
	joinProfiles := NewJoin("customers", "id", "customers_profiles", "customer_id")
	q.Joins = []Join{joinCities, joinProfiles}

	// Create filters
	filter := data.NewFilter() // AND logic by default

	// Filter 1: bio contains "oper" (case-insensitive)
	bioCriterion, _ := data.NewStringCriterion("bio", data.CriterionOpInci, "oper")

	// Filter 2: cities.name equals "Rotterdam"
	cityCriterion, _ := data.NewStringCriterion("cities.name", data.CriterionOpEq, "Rotterdam")

	// Filter 3: is_active equals 'true' (PostgreSQL casts BOOLEAN to TEXT as 'true' or 'false')
	activeCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")

	filter.Criteria = []data.Criterion{bioCriterion, cityCriterion, activeCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()

	// Expected SQL with JOINs and WHERE clause (PostgreSQL flavor with double quotes)
	// BuildFilterSql adds CAST for type safety, LOWER for case-insensitive comparison, and CONCAT for LIKE patterns
	// Note: PostgreSQL uses TEXT for string casts (not CHAR which truncates to CHAR(1))
	// Note: PostgreSQL casts BOOLEAN to TEXT as 'true' or 'false', so we compare with 'true'
	expectedSQL := "SELECT \"customers\".\"id\", \"customers\".\"first_name\", \"customers\".\"last_name\", \"customers\".\"date_of_birth\" AS dob, \"cities\".\"name\" AS city_name, \"customers_profiles\".\"bio\"" +
		" FROM \"customers\"" +
		" INNER JOIN \"cities\" ON \"customers\".\"city_id\" = \"cities\".\"id\"" +
		" INNER JOIN \"customers_profiles\" ON \"customers\".\"id\" = \"customers_profiles\".\"customer_id\"" +
		" WHERE (LOWER(CAST(\"customers_profiles\".\"bio\" AS TEXT)) LIKE  LOWER(CONCAT('%', CAST(:filter_0_criterion_0_bio AS TEXT), '%'))" +
		" AND CAST(\"cities\".\"name\" AS TEXT) =  CAST(:filter_0_criterion_1_cities.name AS TEXT)" +
		" AND CAST(\"customers\".\"is_active\" AS TEXT) =  CAST(:filter_0_criterion_2_is_active AS TEXT))" +
		" LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// Execute query and verify results
	// Expected: 4 customers (all active Rotterdam residents with "oper" in bio)
	// - CUS16 - Lars van Leeuwen: "Backend developer..." (contains "oper")
	// - CUS17 - Sanne Dekker: "Site reliability operator..." (contains "oper")
	// - CUS18 - Thijs Brouwer: "Embedded systems developer..." (contains "oper")
	// - CUS20 - Sem de Wit: "Cloud developer..." (contains "oper")
	// Note: CUS19 (Lotte Vermeer) is excluded because is_active = FALSE

	// Substitute named parameters for PostgreSQL execution
	execSQL := substituteNamedParameters(sqlQuery, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := postgresDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	expectedCustomers := map[string]bool{
		"CUS16": false, // Lars van Leeuwen
		"CUS17": false, // Sanne Dekker
		"CUS18": false, // Thijs Brouwer
		"CUS20": false, // Sem de Wit
	}

	count := 0
	var customerID, firstName, lastName, dob, cityName, bio string
	for rows.Next() {
		err := rows.Scan(&customerID, &firstName, &lastName, &dob, &cityName, &bio)
		if err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		// Verify the result is one of the expected customers
		if _, ok := expectedCustomers[customerID]; !ok {
			t.Errorf("Unexpected customer: %s", customerID)
		} else {
			expectedCustomers[customerID] = true
			t.Logf("✓ Found expected customer: %s - %s %s (city: %s)", customerID, firstName, lastName, cityName)
		}

		// Verify common criteria
		if cityName != "Rotterdam" {
			t.Errorf("Expected city 'Rotterdam', got %s for customer %s", cityName, customerID)
		}
		if !strings.Contains(strings.ToLower(bio), "oper") {
			t.Errorf("Expected bio to contain 'oper', got: %s for customer %s", bio, customerID)
		}
	}

	if count != 4 {
		t.Errorf("Expected 4 customers matching criteria, got %d\nSQL: %s", count, execSQL)
	}

	// Verify all expected customers were found
	for custID, found := range expectedCustomers {
		if !found {
			t.Errorf("Expected customer %s was not found in results", custID)
		}
	}
}

// ============================================================================
// GROUP BY and HAVING Tests
// ============================================================================

// TestMySQLBasicGroupBy tests basic GROUP BY with COUNT aggregate
// SQL Goal:
//
//	SELECT city_id, COUNT(id) as customer_count
//	FROM customers
//	GROUP BY city_id
//
// Expected: Groups customers by city_id with counts
// Test data has:
//   - CTY01 (Amsterdam): 15 customers
//   - CTY02 (Rotterdam): 5 customers
//   - Other cities: 20 customers distributed across 8 cities
func TestMySQLBasicGroupBy(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.GroupBy = []string{"city_id"}

	// SELECT clause with validated aggregate function
	cityDisplay := &data.Display{Field: "city_id", Alias: ""}
	countDisplay := &data.Display{Field: "COUNT(id)", Alias: "customer_count"}
	q.Displays = []*data.Display{cityDisplay, countDisplay}

	expectedSQL := "SELECT `customers`.`city_id`, COUNT(id) AS customer_count FROM `customers` GROUP BY `customers`.`city_id` LIMIT 1000 OFFSET 0"

	actualSQL := q.GetSql()
	if actualSQL != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, actualSQL)
	}

	// Execute query and verify results
	rows, err := mysqlDB.Query(actualSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, actualSQL)
	}
	defer rows.Close()

	cityCount := make(map[string]int)
	for rows.Next() {
		var cityID string
		var count int
		if err := rows.Scan(&cityID, &count); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		cityCount[cityID] = count
		t.Logf("✓ City %s has %d customers", cityID, count)
	}

	// Verify counts for Amsterdam and Rotterdam
	if cityCount["CTY01"] != 15 {
		t.Errorf("Expected 15 customers in Amsterdam (CTY01), got %d", cityCount["CTY01"])
	}
	if cityCount["CTY02"] != 5 {
		t.Errorf("Expected 5 customers in Rotterdam (CTY02), got %d", cityCount["CTY02"])
	}

	// Verify total number of cities
	if len(cityCount) != 10 {
		t.Errorf("Expected 10 cities total, got %d", len(cityCount))
	}
}

// TestMySQLGroupByWithHaving tests GROUP BY with HAVING filter
// SQL Goal:
//
//	SELECT city_id, COUNT(id) as customer_count
//	FROM customers
//	GROUP BY city_id
//	HAVING COUNT(id) > 10
//
// Expected: Only cities with more than 10 customers
// Test data: Only CTY01 (Amsterdam) has 15 customers (> 10)
func TestMySQLGroupByWithHaving(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.GroupBy = []string{"city_id"}

	// SELECT clause with validated aggregate function
	cityDisplay := &data.Display{Field: "city_id", Alias: ""}
	countDisplay := &data.Display{Field: "COUNT(id)", Alias: "customer_count"}
	q.Displays = []*data.Display{cityDisplay, countDisplay}

	// HAVING clause - use aggregate expression as the criterion key
	havingFilter := data.NewFilter()
	// NEW APPROACH: Use the aggregate expression as the key
	havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
	havingFilter.Criteria = []data.Criterion{havingCriterion}
	q.Filters = []*data.Filter{havingFilter}

	expectedSQL := "SELECT `customers`.`city_id`, COUNT(id) AS customer_count FROM `customers` GROUP BY `customers`.`city_id` HAVING COUNT(id) > CAST(:filter_0_criterion_0_COUNT(id) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

	actualSQL := q.GetSql()
	if actualSQL != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, actualSQL)
	}

	// Execute query and verify results
	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(actualSQL, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var cityID string
		var customerCount int
		if err := rows.Scan(&cityID, &customerCount); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		t.Logf("✓ City %s has %d customers (> 10)", cityID, customerCount)

		// Should only be Amsterdam (CTY01) with 15 customers
		if cityID != "CTY01" {
			t.Errorf("Expected only CTY01 (Amsterdam), got %s", cityID)
		}
		if customerCount != 15 {
			t.Errorf("Expected 15 customers for CTY01, got %d", customerCount)
		}
	}

	if count != 1 {
		t.Errorf("Expected 1 city with > 10 customers, got %d", count)
	}
}

// TestMySQLWhereGroupByHaving tests WHERE + GROUP BY + HAVING combination
// SQL Goal:
//
//	SELECT city_id, AVG(assets) as avg_assets
//	FROM customers
//	WHERE is_active = true
//	GROUP BY city_id
//	HAVING AVG(assets) > 100000
//	ORDER BY avg_assets DESC
//
// Expected: Cities where active customers have average assets > 100,000
func TestMySQLWhereGroupByHaving(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.GroupBy = []string{"city_id"}

	// SELECT clause with validated aggregate function
	cityDisplay := &data.Display{Field: "city_id", Alias: ""}
	avgDisplay := &data.Display{Field: "AVG(assets)", Alias: "avg_assets"}
	q.Displays = []*data.Display{cityDisplay, avgDisplay}

	// WHERE clause (filters rows before grouping)
	// Note: MySQL stores BOOLEAN as TINYINT(1), so we compare with "1"
	whereFilter := data.NewFilter()
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
	whereFilter.Criteria = []data.Criterion{isActiveCriterion}

	// HAVING clause (filters groups after aggregation)
	// NEW APPROACH: Use the aggregate expression as the key
	havingFilter := data.NewFilter()
	avgCriterion, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "100000")
	havingFilter.Criteria = []data.Criterion{avgCriterion}

	q.Filters = []*data.Filter{whereFilter, havingFilter}

	// ORDER BY - can reference the alias from SELECT
	sort := &data.Sort{Field: "avg_assets", Direction: "DESC"}
	q.Sorts = []*data.Sort{sort}

	// Note: is_active value "1" is detected as numeric, so it uses DECIMAL cast
	expectedSQL := "SELECT `customers`.`city_id`, AVG(assets) AS avg_assets FROM `customers` WHERE CAST(`customers`.`is_active` AS DECIMAL(65,0)) =  CAST(:filter_0_criterion_0_is_active AS DECIMAL(65,0)) GROUP BY `customers`.`city_id` HAVING AVG(assets) > CAST(:filter_1_criterion_0_AVG(assets) AS DECIMAL(65,0)) ORDER BY `avg_assets` DESC LIMIT 1000 OFFSET 0"

	actualSQL := q.GetSql()
	if actualSQL != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, actualSQL)
	}

	// Execute query and verify results
	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(actualSQL, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	// Verify results are sorted by avg_assets DESC
	var previousAvg float64 = 999999999.0
	count := 0
	for rows.Next() {
		var cityID string
		var avgAssets float64
		if err := rows.Scan(&cityID, &avgAssets); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		t.Logf("✓ City %s has avg_assets = %.2f (> 100000, sorted DESC)", cityID, avgAssets)

		// Verify avg_assets > 100000
		if avgAssets <= 100000 {
			t.Errorf("Expected avg_assets > 100000, got %f for city %s", avgAssets, cityID)
		}

		// Verify descending order
		if avgAssets > previousAvg {
			t.Errorf("Results not sorted correctly: %f should come before %f", previousAvg, avgAssets)
		}
		previousAvg = avgAssets
	}

	if count == 0 {
		t.Errorf("Expected at least 1 city with avg_assets > 100000, got 0")
	}
}

// TestMySQLMultipleGroupByFields tests GROUP BY with multiple fields
// SQL Goal:
//
//	SELECT city_id, is_active, COUNT(*) as count, AVG(assets) as avg_assets
//	FROM customers
//	GROUP BY city_id, is_active
//	HAVING COUNT(*) > 3
//
// Expected: Groups of city_id + is_active combinations with >3 customers
func TestMySQLMultipleGroupByFields(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql
	q.GroupBy = []string{"city_id", "is_active"}

	// SELECT clause with multiple aggregate functions
	displays := []*data.Display{
		{Field: "city_id", Alias: ""},
		{Field: "is_active", Alias: ""},
		{Field: "COUNT(*)", Alias: "count"},         // Validated aggregate
		{Field: "AVG(assets)", Alias: "avg_assets"}, // Validated aggregate
	}
	q.Displays = displays

	// HAVING clause - use aggregate expression as key
	havingFilter := data.NewFilter()
	countCriterion, _ := data.NewStringCriterion("COUNT(*)", data.CriterionOpGt, "3")
	havingFilter.Criteria = []data.Criterion{countCriterion}
	q.Filters = []*data.Filter{havingFilter}

	expectedSQL := "SELECT `customers`.`city_id`, `customers`.`is_active`, COUNT(*) AS count, AVG(assets) AS avg_assets FROM `customers` GROUP BY `customers`.`city_id`, `customers`.`is_active` HAVING COUNT(*) > CAST(:filter_0_criterion_0_COUNT(*) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

	actualSQL := q.GetSql()
	if actualSQL != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, actualSQL)
	}

	// Execute query and verify results
	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(actualSQL, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var cityID string
		var isActive bool
		var customerCount int
		var avgAssets float64
		if err := rows.Scan(&cityID, &isActive, &customerCount, &avgAssets); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		t.Logf("✓ City %s, active=%v: count=%d, avg_assets=%.2f (count > 3)", cityID, isActive, customerCount, avgAssets)

		// Verify count > 3
		if customerCount <= 3 {
			t.Errorf("Expected count > 3, got %d for city %s, active=%v", customerCount, cityID, isActive)
		}
	}

	// Expected groups with > 3 customers:
	// - CTY01 (Amsterdam) + active: 13 customers
	// - CTY01 (Amsterdam) + inactive: 2 customers (excluded, <= 3)
	// - CTY02 (Rotterdam) + active: 4 customers
	// - Other cities have smaller groups
	if count < 2 {
		t.Errorf("Expected at least 2 groups with > 3 customers, got %d", count)
	}
}

// TestMySQLJoinGroupByHaving tests JOIN + GROUP BY + HAVING combination
// SQL Goal:
//
//	SELECT cities.name, COUNT(customers.id) as customer_count
//	FROM customers
//	INNER JOIN cities ON customers.city_id = cities.id
//	GROUP BY cities.name
//	HAVING COUNT(customers.id) > 5
//
// Expected: Cities with more than 5 customers
// Test data: Amsterdam (15), Rotterdam (5 - excluded), and possibly some other cities
func TestMySQLJoinGroupByHaving(t *testing.T) {
	q := NewSqlQuery("customers")
	q.Flavor = FlavorMysql

	// JOIN
	join := Join{
		Type: JoinTypeInner,
		Owner: Member{
			Table: "customers",
			Field: "city_id",
		},
		Foreigner: Member{
			Table: "cities",
			Field: "id",
		},
	}
	q.Joins = []Join{join}

	// Field mapping
	q.FieldMap = map[string]string{
		"name": "cities",
	}

	// GROUP BY
	q.GroupBy = []string{"name"} // cities.name (will be qualified via FieldMap)

	// SELECT clause with validated aggregate
	displays := []*data.Display{
		{Field: "name", Alias: "city_name"},
		{Field: "COUNT(customers.id)", Alias: "customer_count"},
	}
	q.Displays = displays

	// HAVING clause - use full aggregate expression as key
	havingFilter := data.NewFilter()
	countCriterion, _ := data.NewStringCriterion("COUNT(customers.id)", data.CriterionOpGt, "5")
	havingFilter.Criteria = []data.Criterion{countCriterion}
	q.Filters = []*data.Filter{havingFilter}

	expectedSQL := "SELECT `cities`.`name` AS city_name, COUNT(customers.id) AS customer_count FROM `customers` INNER JOIN `cities` ON `customers`.`city_id` = `cities`.`id` GROUP BY `cities`.`name` HAVING COUNT(customers.id) > CAST(:filter_0_criterion_0_COUNT(customers.id) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

	actualSQL := q.GetSql()
	if actualSQL != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, actualSQL)
	}

	// Execute query and verify results
	// Substitute named parameters for MySQL execution
	execSQL := substituteNamedParameters(actualSQL, q.Parameters)

	t.Logf("Executing SQL: %s", execSQL)
	t.Logf("Parameters: %v", q.Parameters)

	rows, err := mysqlDB.Query(execSQL)
	if err != nil {
		t.Fatalf("Failed to execute query: %v\nSQL: %s", err, execSQL)
	}
	defer rows.Close()

	count := 0
	foundAmsterdam := false
	for rows.Next() {
		var cityName string
		var customerCount int
		if err := rows.Scan(&cityName, &customerCount); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		count++

		t.Logf("✓ City %s has %d customers (> 5)", cityName, customerCount)

		// Verify count > 5
		if customerCount <= 5 {
			t.Errorf("Expected count > 5, got %d for city %s", customerCount, cityName)
		}

		// Amsterdam should definitely be in the results
		if cityName == "Amsterdam" {
			foundAmsterdam = true
			if customerCount != 15 {
				t.Errorf("Expected 15 customers in Amsterdam, got %d", customerCount)
			}
		}
	}

	if !foundAmsterdam {
		t.Errorf("Expected Amsterdam in results (has 15 customers)")
	}

	// Rotterdam has exactly 5 customers, so should be excluded (> 5, not >= 5)
	if count < 1 {
		t.Errorf("Expected at least 1 city with > 5 customers, got %d", count)
	}
}
