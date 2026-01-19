# SQL Query Builder - Logging Examples

This directory contains examples demonstrating the logging capabilities of the SQL query builder and filter system.

## Overview

The SQL query builder and filter system support optional logging using [Zap](https://github.com/uber-go/zap) logger. This is useful for:

- **Debugging**: See exactly what SQL is being generated
- **Performance monitoring**: Track filter complexity and parameter counts
- **Error tracking**: Identify issues in filter construction

## Features

### Query Builder Logging

The `QueryBuilder` struct has an optional `Logger` field that accepts a `*zap.Logger`:

```go
q := sql.NewSqlQuery("customers")
q.Logger = logger  // Attach logger for debugging
```

When a logger is attached, the query builder will log:

- **Query construction start**: Table name, flavor, filter count, sort count, join count
- **WHERE clause building**: Filter count
- **WHERE clause built**: Generated clause and parameter count
- **Query construction complete**: Final SQL and total parameter count
- **Errors**: Any errors during filter SQL generation

### Filter Builder Logging

The `BuildFilterSql` function accepts an optional logger parameter:

```go
clause, err := sql.BuildFilterSql(
    filters,
    fieldMap,
    "customers",
    sql.FlavorMysql,
    false,
    "",
    logger,  // Optional logger
)
```

When a logger is provided, the filter builder will log:

- **Filter processing start**: Filter count, table, flavor, collation settings
- **Filter split**: WHERE filter count, HAVING filter count
- **Filter processing complete**: Generated statement and parameter count
- **Errors**: Any errors during WHERE or HAVING clause construction

## Log Levels

The logging uses the following Zap log levels:

- **Debug**: Normal operation logs (query building, filter processing)
- **Error**: Error conditions (failed to build filter SQL, invalid criteria)

## Running the Example

```bash
cd common-go/db/sql/examples
go run logging_example.go
```

### Expected Output

The example will show:

1. **Query with logging enabled**: Debug logs showing the query building process
2. **Filter with logging enabled**: Debug logs showing the filter SQL generation
3. **Query without logging**: No debug output, just the final SQL

### Sample Debug Output

```
2024-01-19T10:30:45.123Z	DEBUG	sql/query.go:70	Building SQL query	{"table": "customers", "flavor": "mysql", "filter_count": 1, "sort_count": 0, "join_count": 0}
2024-01-19T10:30:45.124Z	DEBUG	sql/query.go:204	Building WHERE clause	{"filter_count": 1}
2024-01-19T10:30:45.125Z	DEBUG	sql/filter.go:349	Building filter SQL	{"filter_count": 1, "default_table": "customers", "flavor": "mysql", "use_collation": false}
2024-01-19T10:30:45.126Z	DEBUG	sql/filter.go:371	Split filters	{"where_filter_count": 1, "having_filter_count": 0}
2024-01-19T10:30:45.127Z	DEBUG	sql/filter.go:427	Built filter SQL	{"statement": "WHERE (CAST(`customers`.`is_active` AS CHAR) = CAST(:filter_0_criterion_0_is_active AS CHAR) AND CAST(`customers`.`assets` AS DECIMAL(65,0)) > CAST(:filter_0_criterion_1_assets AS DECIMAL(65,0)))", "parameter_count": 2}
2024-01-19T10:30:45.128Z	DEBUG	sql/query.go:226	Built WHERE clause	{"clause": "WHERE (...)", "parameter_count": 2}
2024-01-19T10:30:45.129Z	DEBUG	sql/query.go:101	Generated SQL query	{"sql": "SELECT * FROM `customers` WHERE (...) LIMIT 50 OFFSET 0", "parameter_count": 2}
```

## Best Practices

### Development vs Production

Use different logger configurations for development and production:

```go
// Development - verbose logging
logger, _ := zap.NewDevelopment()

// Production - structured JSON logging
logger, _ := zap.NewProduction()
```

### Optional Logging

Logging is completely optional. If you don't need it, simply don't set the logger:

```go
q := sql.NewSqlQuery("customers")
// No logger set - no debug output
```

### Performance Considerations

- Logging has minimal performance impact when disabled (nil check)
- Debug logs are only generated when a logger is attached
- Consider using sampling in high-throughput production environments

## Integration with Applications

In a typical application using the bootstrap package:

```go
// In your application startup
app := bootstrap.NewApp()

// Create query builder with app logger
q := sql.NewSqlQuery("customers")
q.Logger = app.Logger  // Use application logger

// The query builder will now log to your application's logger
```

## See Also

- [Zap Logger Documentation](https://pkg.go.dev/go.uber.org/zap)
- [Query Builder Documentation](../README.md)
- [Filter System Documentation](../FILTER_INTEGRATION_DESIGN.md)

