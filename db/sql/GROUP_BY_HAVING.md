# GROUP BY and HAVING Clause Support

This document describes how to use the GROUP BY and HAVING clause features in the SQL query builder.

## Table of Contents
- [Overview](#overview)
- [GROUP BY Clause](#group-by-clause)
- [HAVING Clause](#having-clause)
- [Aggregate Functions](#aggregate-functions)
- [Complete Examples](#complete-examples)
- [Security Considerations](#security-considerations)

## Overview

The query builder supports SQL aggregation through GROUP BY and HAVING clauses, allowing you to:
- Group rows by one or more fields
- Apply aggregate functions (COUNT, AVG, SUM, MAX, MIN)
- Filter groups using HAVING conditions
- Combine with WHERE, JOIN, and ORDER BY clauses

**SQL Clause Order:**
```
SELECT ... FROM ... JOIN ... WHERE ... GROUP BY ... HAVING ... ORDER BY ... LIMIT ... OFFSET
```

## GROUP BY Clause

### Basic Usage

Group results by one or more fields using the `GroupBy` field:

```go
q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    GroupBy:  []string{"city_id"},
    Limit:    1000,
    Offset:   0,
}
```

### Multiple Fields

Group by multiple fields:

```go
q.GroupBy = []string{"city_id", "is_active"}
```

This generates:
```sql
GROUP BY `customers`.`city_id`, `customers`.`is_active`
```

## HAVING Clause

### Basic Usage

Filter groups using aggregate functions in HAVING clauses. Use the aggregate expression as the criterion key:

```go
// Create a HAVING criterion: COUNT(id) > 10
havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{havingFilter},
    Limit:    1000,
}
```

This generates:
```sql
SELECT * FROM `customers` 
GROUP BY `customers`.`city_id` 
HAVING COUNT(id) > CAST(:filter_0_criterion_0_COUNT(id) AS DECIMAL(65,0))
```

### WHERE vs HAVING

- **WHERE**: Filters rows **before** grouping
- **HAVING**: Filters groups **after** aggregation

```go
// WHERE filter: only active customers
whereCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
whereFilter := &data.Filter{
    Criteria: []data.Criterion{whereCriterion},
    Logic:    data.FilterLogicAnd,
}

// HAVING filter: groups with AVG(assets) > 50000
havingCriterion, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "50000")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{whereFilter, havingFilter},
}
```

## Aggregate Functions

### Supported Functions

The query builder supports these aggregate functions:
- **COUNT** - Count rows or non-null values
- **AVG** - Calculate average
- **SUM** - Calculate sum
- **MAX** - Find maximum value
- **MIN** - Find minimum value

### Using Aggregates in SELECT

Use `Display` to include aggregate expressions in SELECT with aliases:

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
    {Field: "AVG(assets)", Alias: "avg_assets"},
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
}
```

This generates:
```sql
SELECT `customers`.`city_id`, COUNT(id) AS customer_count, AVG(assets) AS avg_assets
FROM `customers`
GROUP BY `customers`.`city_id`
```

### Aggregate Function Syntax

Valid aggregate expressions:
- `COUNT(*)` - Count all rows
- `COUNT(field_name)` - Count non-null values
- `AVG(field_name)` - Average of field
- `SUM(field_name)` - Sum of field
- `MAX(field_name)` - Maximum value
- `MIN(field_name)` - Minimum value

Field names can be:
- Simple: `COUNT(id)`
- Qualified: `COUNT(customers.id)`

## Complete Examples

### Example 1: Cities with Many Customers

Find cities with more than 10 customers:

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

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{havingFilter},
    Limit:    1000,
}
```

### Example 2: Active Customers by City with High Average Assets

Find cities where active customers have average assets > 50000:

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "AVG(assets)", Alias: "avg_assets"},
}

whereCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
whereFilter := &data.Filter{
    Criteria: []data.Criterion{whereCriterion},
    Logic:    data.FilterLogicAnd,
}

havingCriterion, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "50000")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

sort := &data.Sort{Field: "avg_assets", Direction: "DESC"}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{whereFilter, havingFilter},
    Sorts:    []*data.Sort{sort},
    Limit:    1000,
}
```

### Example 3: JOIN with GROUP BY and HAVING

Group customers by city with JOIN to get city names:

```go
displays := []*data.Display{
    {Field: "cities.name", Alias: "city_name"},
    {Field: "COUNT(customers.id)", Alias: "customer_count"},
    {Field: "AVG(customers.assets)", Alias: "avg_assets"},
}

join := NewJoin("cities", "customers.city_id", "cities.id")

havingCriterion, _ := data.NewStringCriterion("COUNT(customers.id)", data.CriterionOpGt, "5")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

sort := &data.Sort{Field: "customer_count", Direction: "DESC"}

fieldMap := map[string]string{
    "name":           "cities",
    "id":             "customers",
    "city_id":        "customers",
    "assets":         "customers",
    "customer_count": "having",
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    Joins:    []Join{join},
    GroupBy:  []string{"cities.id", "cities.name"},
    Filters:  []*data.Filter{havingFilter},
    Sorts:    []*data.Sort{sort},
    FieldMap: fieldMap,
    Limit:    1000,
}
```

### Example 4: Multiple GROUP BY Fields

Group by multiple dimensions:

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "is_active", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
    {Field: "SUM(assets)", Alias: "total_assets"},
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id", "is_active"},
    Limit:    1000,
}
```

This generates:
```sql
SELECT `customers`.`city_id`, `customers`.`is_active`,
       COUNT(id) AS customer_count, SUM(assets) AS total_assets
FROM `customers`
GROUP BY `customers`.`city_id`, `customers`.`is_active`
```

## Security Considerations

### Aggregate Function Validation

The query builder validates all aggregate expressions to prevent SQL injection:

1. **Whitelist Validation**: Only approved functions are allowed (COUNT, AVG, SUM, MAX, MIN)
2. **Field Name Validation**: Field names must match pattern `^[a-zA-Z0-9_\.]+$`
3. **Syntax Validation**: Expressions must follow exact syntax: `FUNCTION(field_name)`

### Invalid Examples

These will be rejected:

```go
// ❌ Invalid function
"EXEC(malicious_code)"  // Not in whitelist

// ❌ Invalid field name
"COUNT(id; DROP TABLE users)"  // Contains semicolon

// ❌ Extra SQL after function
"COUNT(id) OR 1=1"  // SQL injection attempt

// ❌ Invalid syntax
"COUNT id"  // Missing parentheses
```

### Valid Examples

These will be accepted:

```go
// ✅ Simple field
"COUNT(id)"

// ✅ Qualified field
"COUNT(customers.id)"

// ✅ Special COUNT(*) syntax
"COUNT(*)"

// ✅ All supported functions
"AVG(assets)"
"SUM(revenue)"
"MAX(created_at)"
"MIN(price)"
```

## Best Practices

### 1. Always Use GROUP BY with Aggregates

When using aggregate functions in SELECT, always include GROUP BY for non-aggregated fields:

```go
// ✅ Good: GROUP BY includes all non-aggregated fields
displays := []*data.Display{
    {Field: "city_id", Alias: ""},           // Non-aggregated - in GROUP BY
    {Field: "COUNT(id)", Alias: "count"},    // Aggregated
}
q.GroupBy = []string{"city_id"}

// ❌ Bad: Missing GROUP BY
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "count"},
}
q.GroupBy = nil  // Will cause SQL error
```

### 2. Use Aliases for Aggregate Expressions

Always provide aliases for aggregate expressions to make results easier to work with:

```go
// ✅ Good: Clear aliases
displays := []*data.Display{
    {Field: "COUNT(id)", Alias: "customer_count"},
    {Field: "AVG(assets)", Alias: "avg_assets"},
}

// ❌ Less ideal: No aliases (results will use full expression as column name)
displays := []*data.Display{
    {Field: "COUNT(id)", Alias: ""},
    {Field: "AVG(assets)", Alias: ""},
}
```

### 3. Use WHERE to Filter Before Grouping

Filter rows with WHERE before grouping to improve performance:

```go
// ✅ Good: Filter with WHERE first, then group, then filter groups with HAVING
whereCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
whereFilter := &data.Filter{Criteria: []data.Criterion{whereCriterion}}

havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
havingFilter := &data.Filter{Criteria: []data.Criterion{havingCriterion}}

q.Filters = []*data.Filter{whereFilter, havingFilter}
```

### 4. Order Results by Aggregate Values

You can sort by aggregate expressions using their aliases:

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
}

sort := &data.Sort{Field: "customer_count", Direction: "DESC"}

q := &QueryBuilder{
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Sorts:    []*data.Sort{sort},
}
```

## Troubleshooting

### Common Issues

**Issue**: "Invalid aggregate expression"
- **Cause**: Using unsupported function or invalid syntax
- **Solution**: Use only COUNT, AVG, SUM, MAX, MIN with valid field names

**Issue**: SQL error "column must appear in GROUP BY"
- **Cause**: Non-aggregated field in SELECT not in GROUP BY
- **Solution**: Add all non-aggregated fields to GroupBy slice

**Issue**: HAVING filter not working
- **Cause**: Using regular field name instead of aggregate expression
- **Solution**: Use aggregate expression as criterion key: `"COUNT(id)"` not `"id"`

**Issue**: Empty results with HAVING
- **Cause**: HAVING filter too restrictive or applied to wrong field
- **Solution**: Test query without HAVING first, then add HAVING incrementally

## Migration from Legacy "having" Key

**Old approach** (deprecated but still supported):
```go
// ❌ Old: Generic "having" key
havingCriterion, _ := data.NewStringCriterion("having", data.CriterionOpGt, "10")
```

**New approach** (recommended):
```go
// ✅ New: Explicit aggregate expression
havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
```

The new approach is more explicit and allows multiple HAVING conditions on different aggregates.

## Related Documentation

- Filter System - Learn about filter operators and logic
- JOIN Support - Learn about JOIN operations
- Query Builder - Main query builder documentation

## Version History

- **v0.8.0** (2026-01-21) - Added GROUP BY and HAVING support with aggregate function validation
