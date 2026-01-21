# SQL Query Builder

A flexible, type-safe SQL query builder for Go with support for multiple database flavors (MySQL, PostgreSQL, BigQuery).

## Features

- ✅ **Multiple Database Flavors**: MySQL, PostgreSQL, BigQuery
- ✅ **Type-Safe Query Building**: Structured approach to building SQL queries
- ✅ **Advanced Filtering**: Comprehensive filter system with multiple operators
- ✅ **JOIN Support**: INNER, LEFT, RIGHT, FULL OUTER joins
- ✅ **GROUP BY and HAVING**: Full aggregation support with validated aggregate functions
- ✅ **Sorting**: Multi-field sorting with ASC/DESC
- ✅ **Pagination**: LIMIT and OFFSET support
- ✅ **Field Mapping**: Map logical field names to physical table columns
- ✅ **Named Parameters**: Automatic parameter generation for safe SQL execution
- ✅ **Logging Support**: Optional Zap logger integration for debugging
- ✅ **SQL Injection Prevention**: Whitelist validation and parameterized queries

## Quick Start

### Basic Query

```go
import "github.com/endor42/common-go/db/sql"

q := &sql.QueryBuilder{
    Flavor: "mysql",
    Table:  "customers",
    Fields: []string{"id", "name", "email"},
    Limit:  100,
    Offset: 0,
}

sqlQuery := q.GetSql()
// SELECT `id`, `name`, `email` FROM `customers` LIMIT 100 OFFSET 0
```

### Query with Filters

```go
import "github.com/endor42/common-go/data"

// Create filter: is_active = 1
criterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
filter := &data.Filter{
    Criteria: []data.Criterion{criterion},
    Logic:    data.FilterLogicAnd,
}

q := &sql.QueryBuilder{
    Flavor:  "mysql",
    Table:   "customers",
    Filters: []*data.Filter{filter},
    Limit:   100,
}

sqlQuery := q.GetSql()
parameters := q.Parameters
// Execute with named parameters
```

### Query with JOIN

```go
join := sql.NewJoin("cities", "customers.city_id", "cities.id")

q := &sql.QueryBuilder{
    Flavor: "mysql",
    Table:  "customers",
    Joins:  []sql.Join{join},
    Fields: []string{"customers.name", "cities.name"},
}
```

### Query with GROUP BY and HAVING

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
}

havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q := &sql.QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{havingFilter},
}
```

## Documentation

### Core Features
- **[Filter System](./FILTER_INTEGRATION_DESIGN.md)** - Comprehensive filtering with multiple operators
- **[GROUP BY and HAVING](./GROUP_BY_HAVING.md)** - Full aggregation support (v0.8.0+)
- **[GROUP BY Quick Start](./GROUP_BY_HAVING_QUICKSTART.md)** - Quick reference for aggregations
- **[Integration Tests](./INTEGRATION_TESTS.md)** - Docker-based integration testing

### Examples
- **[Examples Directory](./examples/)** - Working code examples
- **[Logging Example](./examples/logging_example.go)** - Using Zap logger with query builder

## Supported Filter Operators

| Operator | Description | Example |
|----------|-------------|---------|
| `eq` | Equals (case-sensitive) | `name = 'John'` |
| `eqi` | Equals (case-insensitive) | `LOWER(name) = LOWER('john')` |
| `ne` | Not equals (case-sensitive) | `status != 'inactive'` |
| `nei` | Not equals (case-insensitive) | `LOWER(status) != LOWER('inactive')` |
| `lt` | Less than | `age < 30` |
| `le` | Less than or equal | `price <= 100` |
| `gt` | Greater than | `score > 80` |
| `ge` | Greater than or equal | `quantity >= 10` |
| `inc` | Contains (case-sensitive) | `name LIKE '%John%'` |
| `inci` | Contains (case-insensitive) | `LOWER(name) LIKE LOWER('%john%')` |
| `ninc` | Not contains (case-sensitive) | `name NOT LIKE '%test%'` |
| `ninci` | Not contains (case-insensitive) | `LOWER(name) NOT LIKE LOWER('%test%')` |
| `begins` | Begins with (case-sensitive) | `name LIKE 'John%'` |
| `beginsi` | Begins with (case-insensitive) | `LOWER(name) LIKE LOWER('john%')` |
| `nbegins` | Not begins with (case-sensitive) | `name NOT LIKE 'Test%'` |
| `nbeginsi` | Not begins with (case-insensitive) | `LOWER(name) NOT LIKE LOWER('test%')` |
| `re` | Regex match | `name REGEXP '^[A-Z]'` (MySQL) |
| `in` | In list (case-sensitive) | `status IN ('active', 'pending')` |
| `ini` | In list (case-insensitive) | `LOWER(status) IN (LOWER('active'), LOWER('pending'))` |
| `nin` | Not in list (case-sensitive) | `status NOT IN ('deleted', 'archived')` |
| `nini` | Not in list (case-insensitive) | `LOWER(status) NOT IN (LOWER('deleted'))` |
| `bool` | Boolean comparison | `is_active = true` |

## Supported Aggregate Functions

| Function | Description | Example |
|----------|-------------|---------|
| `COUNT(field)` | Count non-null values | `COUNT(id)` |
| `COUNT(*)` | Count all rows | `COUNT(*)` |
| `AVG(field)` | Calculate average | `AVG(assets)` |
| `SUM(field)` | Calculate sum | `SUM(revenue)` |
| `MAX(field)` | Find maximum | `MAX(created_at)` |
| `MIN(field)` | Find minimum | `MIN(price)` |

## Database Flavors

### MySQL
```go
q := &sql.QueryBuilder{
    Flavor: "mysql",
    Table:  "users",
}
// Uses backticks: SELECT `id` FROM `users`
```

### PostgreSQL
```go
q := &sql.QueryBuilder{
    Flavor: "postgres",
    Table:  "users",
}
// Uses double quotes: SELECT "id" FROM "users"
```

### BigQuery
```go
q := &sql.QueryBuilder{
    Flavor: "bigquery",
    Table:  "project.dataset.users",
}
// Uses backticks: SELECT `id` FROM `project.dataset.users`
```

## QueryBuilder Structure

```go
type QueryBuilder struct {
    Flavor     string              // Database flavor: "mysql", "postgres", "bigquery"
    Filters    []*data.Filter      // WHERE and HAVING filters
    Sorts      []*data.Sort        // ORDER BY clauses
    Displays   []*data.Display     // SELECT fields with optional aliases
    Table      string              // Main table name
    Joins      []Join              // JOIN clauses
    Fields     []string            // SELECT fields (used if Displays is empty)
    FieldMap   map[string]string   // Map logical field names to table names
    GroupBy    []string            // GROUP BY fields
    Limit      int                 // LIMIT value
    Offset     int                 // OFFSET value
    Statement  string              // Generated SQL statement
    Parameters map[string]string   // Named parameters for safe execution
    Logger     *zap.Logger         // Optional logger for debugging
}
```

## Advanced Features

### Field Mapping

Map logical field names to physical table columns:

```go
fieldMap := map[string]string{
    "customer_name": "customers",
    "city_name":     "cities",
    "order_total":   "orders",
}

q := &sql.QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    FieldMap: fieldMap,
}
```

### Display Fields with Aliases

Use Display to specify SELECT fields with aliases:

```go
displays := []*data.Display{
    {Field: "id", Alias: "customer_id"},
    {Field: "name", Alias: "customer_name"},
    {Field: "COUNT(orders.id)", Alias: "order_count"},
}

q := &sql.QueryBuilder{
    Displays: displays,
}
```

### Multiple Filters with Logic

Combine multiple filters with AND/OR logic:

```go
// Filter 1: is_active = 1
criterion1, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
filter1 := &data.Filter{
    Criteria: []data.Criterion{criterion1},
    Logic:    data.FilterLogicAnd,
}

// Filter 2: assets > 50000
criterion2, _ := data.NewStringCriterion("assets", data.CriterionOpGt, "50000")
filter2 := &data.Filter{
    Criteria: []data.Criterion{criterion2},
    Logic:    data.FilterLogicAnd,
}

// Combine with AND logic
q := &sql.QueryBuilder{
    Filters: []*data.Filter{filter1, filter2},
}
```

### Sorting

Sort by one or more fields:

```go
sorts := []*data.Sort{
    {Field: "created_at", Direction: "DESC"},
    {Field: "name", Direction: "ASC"},
}

q := &sql.QueryBuilder{
    Sorts: sorts,
}
```

### Logging

Enable debug logging with Zap logger:

```go
import "go.uber.org/zap"

logger, _ := zap.NewDevelopment()

q := &sql.QueryBuilder{
    Flavor: "mysql",
    Table:  "customers",
    Logger: logger,
}

// Logs will show filter building, SQL generation, etc.
```

## Testing

### Unit Tests

```bash
cd common-go/db/sql
go test -v
```

### Integration Tests

Integration tests use Docker containers for MySQL and PostgreSQL:

```bash
# Start Docker containers
docker-compose up -d

# Run integration tests
go test -v -tags=integration

# Stop containers
docker-compose down
```

## Security

### SQL Injection Prevention

The query builder prevents SQL injection through:

1. **Named Parameters**: All user values are parameterized
2. **Field Name Escaping**: Field and table names are properly escaped
3. **Whitelist Validation**: Aggregate functions are validated against a whitelist
4. **Regex Validation**: Field names in aggregates must match `^[a-zA-Z0-9_\.]+$`

### Safe Usage

```go
// ✅ Safe: User input is parameterized
criterion, _ := data.NewStringCriterion("name", data.CriterionOpEq, userInput)

// ✅ Safe: Aggregate functions are validated
havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")

// ❌ Unsafe: Don't build raw SQL strings
// Use the query builder instead
```

## Performance Tips

1. **Use WHERE before GROUP BY**: Filter rows early to reduce data processed
2. **Index your GROUP BY fields**: Ensure fields in GROUP BY are indexed
3. **Limit result sets**: Always use LIMIT for large tables
4. **Use field mapping**: Helps with query optimization and readability
5. **Test with EXPLAIN**: Use database EXPLAIN to analyze query performance

## Examples

### Complete Example: Customer Analytics

```go
package main

import (
    "fmt"
    "github.com/endor42/common-go/data"
    "github.com/endor42/common-go/db/sql"
)

func main() {
    // Find cities with more than 10 active customers
    // and average assets > 50000, sorted by customer count

    displays := []*data.Display{
        {Field: "city_id", Alias: ""},
        {Field: "COUNT(id)", Alias: "customer_count"},
        {Field: "AVG(assets)", Alias: "avg_assets"},
    }

    // WHERE: Only active customers
    whereCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
    whereFilter := &data.Filter{
        Criteria: []data.Criterion{whereCriterion},
        Logic:    data.FilterLogicAnd,
    }

    // HAVING: More than 10 customers
    havingCriterion1, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")

    // HAVING: Average assets > 50000
    havingCriterion2, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "50000")

    havingFilter := &data.Filter{
        Criteria: []data.Criterion{havingCriterion1, havingCriterion2},
        Logic:    data.FilterLogicAnd,
    }

    // Sort by customer count descending
    sort := &data.Sort{Field: "customer_count", Direction: "DESC"}

    q := &sql.QueryBuilder{
        Flavor:   "mysql",
        Table:    "customers",
        Displays: displays,
        GroupBy:  []string{"city_id"},
        Filters:  []*data.Filter{whereFilter, havingFilter},
        Sorts:    []*data.Sort{sort},
        Limit:    10,
    }

    sqlQuery := q.GetSql()
    parameters := q.Parameters

    fmt.Println("SQL:", sqlQuery)
    fmt.Println("Parameters:", parameters)

    // Execute query with your database driver
    // rows, err := db.NamedQuery(sqlQuery, parameters)
}
```

## Version History

- **v0.8.0** (2026-01-21) - Added GROUP BY and HAVING support with aggregate function validation
- **v0.7.0** (2026-01-20) - Added comprehensive filter system with logging support
- **v0.6.0** - Added JOIN support (INNER, LEFT, RIGHT, FULL OUTER)
- **v0.5.0** - Added Display fields with aliases
- **v0.4.0** - Added Sort support
- **v0.3.0** - Added Filter system
- **v0.2.0** - Added PostgreSQL and BigQuery support
- **v0.1.0** - Initial release with MySQL support

## Contributing

When contributing to this package:

1. Write tests for new features
2. Update documentation
3. Follow existing code style
4. Ensure all tests pass (unit and integration)
5. Update version history

## License

See [LICENSE](../../LICENSE) file in the repository root.


