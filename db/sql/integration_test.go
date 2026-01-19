//go:build integration
// +build integration

package sql

import (
	"database/sql"
	"fmt"
	"os"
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
	filter := data.NewFilter() // AND logic by default
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")
	assetsCriterion, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "100000")
	filter.Criteria = []data.Criterion{isActiveCriterion, assetsCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()
	// Expected SQL with WHERE clause
	// BuildFilterSql adds CAST for type safety and parentheses for grouping
	expectedSQL := "SELECT * FROM `customers` WHERE (CAST(`customers`.`is_active` AS CHAR) =  CAST(:filter_0_criterion_0_is_active AS CHAR) AND CAST(`customers`.`assets` AS DECIMAL(65,0)) > CAST(:filter_0_criterion_1_assets AS DECIMAL(65,0))) LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// TODO: Once filters are wired, execute the query and verify results
	// Expected customers with is_active=TRUE and assets > 100000:
	// From Amsterdam/Rotterdam (20 customers):
	//   CUS01 (125000), CUS03 (250000), CUS07 (310000), CUS12 (145000), CUS15 (420000), CUS17 (195000)
	// From other cities (20 customers):
	//   CUS21 (112000), CUS22 (178000), CUS25 (285000), CUS27 (135000),
	//   CUS31 (245000), CUS35 (125000), CUS37 (198000), CUS39 (156000)
	//   Note: CUS30 has 105000 but is INACTIVE, so excluded
	// Total expected: 14 customers

	// rows, err := mysqlDB.Query(sqlQuery, q.Parameters)
	// if err != nil {
	// 	t.Fatalf("Failed to execute query: %v", err)
	// }
	// defer rows.Close()
	//
	// count := 0
	// for rows.Next() {
	// 	count++
	// }
	//
	// if count != 14 {
	// 	t.Errorf("Expected 14 active customers with assets > 100000, got %d", count)
	// }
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
	filter := data.NewFilter() // AND logic by default
	isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")
	assetsCriterion, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "100000")
	filter.Criteria = []data.Criterion{isActiveCriterion, assetsCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()
	// Expected SQL with WHERE clause
	// BuildFilterSql adds CAST for type safety and parentheses for grouping
	expectedSQL := "SELECT * FROM \"customers\" WHERE (CAST(\"customers\".\"is_active\" AS CHAR) =  CAST(:filter_0_criterion_0_is_active AS CHAR) AND CAST(\"customers\".\"assets\" AS DECIMAL(65,0)) > CAST(:filter_0_criterion_1_assets AS DECIMAL(65,0))) LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// TODO: Once filters are wired, execute the query and verify results
	// Expected: 14 active customers with assets > 100000 (same as MySQL test)

	// rows, err := postgresDB.Query(sqlQuery, q.Parameters)
	// if err != nil {
	// 	t.Fatalf("Failed to execute query: %v", err)
	// }
	// defer rows.Close()
	//
	// count := 0
	// for rows.Next() {
	// 	count++
	// }
	//
	// if count != 14 {
	// 	t.Errorf("Expected 14 active customers with assets > 100000, got %d", count)
	// }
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

	// Filter 3: is_active equals true
	activeCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")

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
		" AND CAST(`customers`.`is_active` AS CHAR) =  CAST(:filter_0_criterion_2_is_active AS CHAR))" +
		" LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// TODO: Once filters are wired, execute the query and verify results
	// Expected: 4 customers (all active Rotterdam residents with "oper" in bio)
	// - CUS16 - Lars van Leeuwen: "Backend developer..." (contains "oper")
	// - CUS17 - Sanne Dekker: "Site reliability operator..." (contains "oper")
	// - CUS18 - Thijs Brouwer: "Embedded systems developer..." (contains "oper")
	// - CUS20 - Sem de Wit: "Cloud developer..." (contains "oper")
	// Note: CUS19 (Lotte Vermeer) is excluded because is_active = FALSE

	// rows, err := mysqlDB.Query(sqlQuery, q.Parameters)
	// if err != nil {
	// 	t.Fatalf("Failed to execute query: %v", err)
	// }
	// defer rows.Close()
	//
	// expectedCustomers := map[string]bool{
	// 	"CUS16": false, // Lars van Leeuwen
	// 	"CUS17": false, // Sanne Dekker
	// 	"CUS18": false, // Thijs Brouwer
	// 	"CUS20": false, // Sem de Wit
	// }
	//
	// count := 0
	// var customerID, firstName, lastName, dob, cityName, bio string
	// for rows.Next() {
	// 	err := rows.Scan(&customerID, &firstName, &lastName, &dob, &cityName, &bio)
	// 	if err != nil {
	// 		t.Fatalf("Failed to scan row: %v", err)
	// 	}
	// 	count++
	//
	// 	// Verify the result is one of the expected customers
	// 	if _, ok := expectedCustomers[customerID]; !ok {
	// 		t.Errorf("Unexpected customer: %s", customerID)
	// 	} else {
	// 		expectedCustomers[customerID] = true
	// 	}
	//
	// 	// Verify common criteria
	// 	if cityName != "Rotterdam" {
	// 		t.Errorf("Expected city 'Rotterdam', got %s for customer %s", cityName, customerID)
	// 	}
	// 	if !strings.Contains(strings.ToLower(bio), "oper") {
	// 		t.Errorf("Expected bio to contain 'oper', got: %s for customer %s", bio, customerID)
	// 	}
	// }
	//
	// if count != 4 {
	// 	t.Errorf("Expected 4 customers matching criteria, got %d", count)
	// }
	//
	// // Verify all expected customers were found
	// for custID, found := range expectedCustomers {
	// 	if !found {
	// 		t.Errorf("Expected customer %s was not found in results", custID)
	// 	}
	// }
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

	// Filter 3: is_active equals true
	activeCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")

	filter.Criteria = []data.Criterion{bioCriterion, cityCriterion, activeCriterion}
	q.Filters = []*data.Filter{filter}

	sqlQuery := q.GetSql()

	// Expected SQL with JOINs and WHERE clause (PostgreSQL flavor with double quotes)
	// BuildFilterSql adds CAST for type safety, LOWER for case-insensitive comparison, and CONCAT for LIKE patterns
	expectedSQL := "SELECT \"customers\".\"id\", \"customers\".\"first_name\", \"customers\".\"last_name\", \"customers\".\"date_of_birth\" AS dob, \"cities\".\"name\" AS city_name, \"customers_profiles\".\"bio\"" +
		" FROM \"customers\"" +
		" INNER JOIN \"cities\" ON \"customers\".\"city_id\" = \"cities\".\"id\"" +
		" INNER JOIN \"customers_profiles\" ON \"customers\".\"id\" = \"customers_profiles\".\"customer_id\"" +
		" WHERE (LOWER(CAST(\"customers_profiles\".\"bio\" AS CHAR)) LIKE  LOWER(CONCAT('%', CAST(:filter_0_criterion_0_bio AS CHAR), '%'))" +
		" AND CAST(\"cities\".\"name\" AS CHAR) =  CAST(:filter_0_criterion_1_cities.name AS CHAR)" +
		" AND CAST(\"customers\".\"is_active\" AS CHAR) =  CAST(:filter_0_criterion_2_is_active AS CHAR))" +
		" LIMIT 50 OFFSET 0"

	if sqlQuery != expectedSQL {
		t.Errorf("Expected SQL: %q, got: %q", expectedSQL, sqlQuery)
	}

	// TODO: Once filters are wired, execute the query and verify results
	// Expected: 4 customers (all active Rotterdam residents with "oper" in bio)
	// - CUS16 - Lars van Leeuwen: "Backend developer..." (contains "oper")
	// - CUS17 - Sanne Dekker: "Site reliability operator..." (contains "oper")
	// - CUS18 - Thijs Brouwer: "Embedded systems developer..." (contains "oper")
	// - CUS20 - Sem de Wit: "Cloud developer..." (contains "oper")
	// Note: CUS19 (Lotte Vermeer) is excluded because is_active = FALSE

	// rows, err := postgresDB.Query(sqlQuery, q.Parameters)
	// if err != nil {
	// 	t.Fatalf("Failed to execute query: %v", err)
	// }
	// defer rows.Close()
	//
	// expectedCustomers := map[string]bool{
	// 	"CUS16": false, // Lars van Leeuwen
	// 	"CUS17": false, // Sanne Dekker
	// 	"CUS18": false, // Thijs Brouwer
	// 	"CUS20": false, // Sem de Wit
	// }
	//
	// count := 0
	// var customerID, firstName, lastName, dob, cityName, bio string
	// for rows.Next() {
	// 	err := rows.Scan(&customerID, &firstName, &lastName, &dob, &cityName, &bio)
	// 	if err != nil {
	// 		t.Fatalf("Failed to scan row: %v", err)
	// 	}
	// 	count++
	//
	// 	// Verify the result is one of the expected customers
	// 	if _, ok := expectedCustomers[customerID]; !ok {
	// 		t.Errorf("Unexpected customer: %s", customerID)
	// 	} else {
	// 		expectedCustomers[customerID] = true
	// 	}
	//
	// 	// Verify common criteria
	// 	if cityName != "Rotterdam" {
	// 		t.Errorf("Expected city 'Rotterdam', got %s for customer %s", cityName, customerID)
	// 	}
	// 	if !strings.Contains(strings.ToLower(bio), "oper") {
	// 		t.Errorf("Expected bio to contain 'oper', got: %s for customer %s", bio, customerID)
	// 	}
	// }
	//
	// if count != 4 {
	// 	t.Errorf("Expected 4 customers matching criteria, got %d", count)
	// }
	//
	// // Verify all expected customers were found
	// for custID, found := range expectedCustomers {
	// 	if !found {
	// 		t.Errorf("Expected customer %s was not found in results", custID)
	// 	}
	// }
}
