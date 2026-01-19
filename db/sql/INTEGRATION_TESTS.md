# Integration Tests

This directory contains integration tests for the SQL query builder that run against real MySQL and PostgreSQL databases using Docker.

## Prerequisites

- Docker and Docker Compose installed
- Go 1.16 or later
- Make (optional, but recommended)

## Quick Start

### Using Make (Recommended)

```bash
# Run all tests (unit + integration)
make test

# Run only unit tests
make test-unit

# Run only integration tests
make test-integration

# Start databases manually
make docker-up

# Stop databases
make docker-down

# Clean up everything
make docker-clean
```

### Manual Setup

1. **Start the databases:**
   ```bash
   docker-compose up -d
   ```

2. **Wait for databases to be ready:**
   ```bash
   # Wait about 10 seconds for databases to initialize
   sleep 10
   ```

3. **Run integration tests:**
   ```bash
   go test -v -tags=integration
   ```

4. **Stop the databases:**
   ```bash
   docker-compose down
   ```

## What's Being Tested

The integration tests verify that our SQL query builder generates valid SQL that works against real databases:

### MySQL Tests
- ✅ Simple SELECT queries with LIMIT/OFFSET
- ✅ Field aliasing with Displays
- ✅ Pagination (LIMIT/OFFSET combinations)
- ✅ Special characters in table names
- ✅ Backtick quoting for identifiers

### PostgreSQL Tests
- ✅ Simple SELECT queries with LIMIT/OFFSET
- ✅ Field aliasing with Displays
- ✅ Pagination (LIMIT/OFFSET combinations)
- ✅ Double quote quoting for identifiers

## Test Data

The databases are initialized with the following tables:

- **users**: 5 test users
- **candidates**: 5 test candidates with firstName, lastName, email, organisation
- **assessments**: 8 test assessments linked to candidates

See `testdata/mysql_init.sql` and `testdata/postgres_init.sql` for details.

## Database Connections

### MySQL
- Host: localhost
- Port: 13306 (mapped from container port 3306)
- Database: testdb
- User: testuser
- Password: testpass

### PostgreSQL
- Host: localhost
- Port: 15432 (mapped from container port 5432)
- Database: testdb
- User: testuser
- Password: testpass

## Troubleshooting

### Port Already in Use

If you get an error about ports already being in use:

```bash
# Check what's using the ports
lsof -i :13306
lsof -i :15432

# Stop any existing containers
docker-compose down
```

**Note:** The test containers use ports 13306 and 15432 to avoid conflicts with other MySQL/PostgreSQL instances that might be running on the standard ports (3306 and 5432).

### Database Not Ready

If tests fail with connection errors, the databases might not be fully initialized:

```bash
# Check container status
docker-compose ps

# Check logs
docker-compose logs mysql
docker-compose logs postgres

# Wait longer before running tests
sleep 15
go test -v -tags=integration
```

### Clean Start

To completely reset the test environment:

```bash
make docker-clean
make test-integration
```

## CI/CD Integration

### Important: Integration Tests are Excluded by Default

Integration tests are tagged with `//go:build integration` and will **NOT** run in CI/CD pipelines by default. This is intentional because:

1. They require Docker containers (MySQL and PostgreSQL)
2. They take longer to run
3. They require additional infrastructure setup

When you run `go test ./...` (as in GitHub Actions), integration tests are automatically excluded.

### Running Integration Tests in CI/CD (Optional)

If you want to run integration tests in your CI/CD pipeline, you need to:

1. Set up Docker containers
2. Use the `-tags=integration` flag

Example GitHub Actions workflow:

```yaml
# Example GitHub Actions workflow for integration tests
- name: Start databases
  run: docker-compose up -d
  working-directory: ./db/sql

- name: Wait for databases
  run: sleep 15

- name: Run integration tests
  run: go test -v -tags=integration -count=1
  working-directory: ./db/sql

- name: Stop databases
  run: docker-compose down
  working-directory: ./db/sql
```

**Note:** The current GitHub Actions workflow in `.github/workflows/go.yml` does NOT run integration tests. Only unit tests are run in CI/CD.

## Adding New Tests

To add new integration tests:

1. Add your test function to `integration_test.go`
2. Use the `mysqlDB` or `postgresDB` connections
3. Tag your test with `// +build integration` at the top of the file
4. Follow the existing test patterns

Example:

```go
func TestMySQLNewFeature(t *testing.T) {
    q := NewSqlQuery("table_name")
    q.Flavor = FlavorMysql
    // ... configure query
    
    sqlQuery := q.GetSql()
    
    rows, err := mysqlDB.Query(sqlQuery)
    if err != nil {
        t.Fatalf("Failed to execute query: %v", err)
    }
    defer rows.Close()
    
    // ... verify results
}
```

