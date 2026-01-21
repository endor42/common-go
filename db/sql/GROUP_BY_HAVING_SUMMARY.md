# GROUP BY and HAVING Implementation Summary

## Overview

This document summarizes the proposed implementation for adding GROUP BY and HAVING clause support with **validated aggregate functions**.

## Key Design Decisions

### 1. Aggregate Function Validation ✅

**Security-First Approach**: Only whitelisted aggregate functions are allowed to prevent SQL injection.

**Supported Functions (Initial)**:
- `COUNT(field)` or `COUNT(*)`
- `AVG(field)`
- `SUM(field)`
- `MAX(field)`
- `MIN(field)`

**Validation Rules**:
- Function name must be in whitelist
- Field name must contain only alphanumeric, underscore, and dot characters
- No additional SQL after closing parenthesis
- `COUNT(*)` is the only function that accepts `*` as argument

### 2. Aggregate Expressions in Criterion Keys

**Old Approach** (problematic):
```go
// Using "having" as key - we don't know which aggregate to use
havingCriterion, _ := data.NewStringCriterion("having", data.CriterionOpGt, "10")
```

**New Approach** (validated):
```go
// Use the full aggregate expression as the key
havingCriterion, _ := data.NewStringCriterion("COUNT(customer_id)", data.CriterionOpGt, "10")
```

The validator ensures `COUNT(customer_id)` is safe before using it in SQL.

### 3. SQL Clause Order

Correct order:
```
SELECT ... FROM ... JOIN ... WHERE ... GROUP BY ... HAVING ... ORDER BY ... LIMIT ... OFFSET
```

**Implementation**: Split `buildWhere()` into:
- `buildWhere()` - WHERE clause only (before GROUP BY)
- `buildHaving()` - HAVING clause only (after GROUP BY)

## Implementation Checklist

### Core Functions to Add

1. **`isValidAggregateExpression(expr string) bool`** (in `utils.go`)
   - Validates aggregate function calls
   - Checks function name against whitelist
   - Validates field name format
   - Prevents SQL injection

2. **`buildGroupBy() string`** (in `query.go`)
   - Builds GROUP BY clause from `QueryBuilder.GroupBy` field
   - Qualifies field names using FieldMap

3. **`buildHaving() string`** (in `query.go`)
   - Builds HAVING clause from HAVING filters
   - Separate from WHERE clause

4. **`isHavingCriterion(criterion) bool`** (in `filter.go`)
   - Detects if criterion should be in HAVING clause
   - Checks for aggregate expressions using validator

### Files to Modify

1. **`query.go`**:
   - Add `GroupBy []string` field to QueryBuilder
   - Implement `buildGroupBy()`
   - Split `buildWhere()` into `buildWhere()` and `buildHaving()`
   - Update `build()` method to call in correct order
   - Update `buildSelect()` to validate aggregate expressions

2. **`filter.go`**:
   - Update `splitFilters()` to use `isHavingCriterion()`
   - Implement `isHavingCriterion()` with validation

3. **`criterion.go`**:
   - Update `CriterionToSqlClause()` to handle aggregate expressions
   - Don't quote/qualify aggregate expressions

4. **`utils.go`**:
   - Add `isValidAggregateExpression()` function
   - Add `supportedAggregateFunctions` constant

5. **`integration_test.go`**:
   - Add 5 comprehensive integration tests

## Test Coverage

### Test 1: Basic GROUP BY with COUNT
```sql
SELECT city, COUNT(customer_id) as customer_count
FROM customers
GROUP BY city
```

### Test 2: GROUP BY with HAVING
```sql
SELECT city, COUNT(customer_id) as customer_count
FROM customers
GROUP BY city
HAVING COUNT(customer_id) > 10
```

### Test 3: WHERE + GROUP BY + HAVING
```sql
SELECT city, AVG(assets) as avg_assets
FROM customers
WHERE is_active = true
GROUP BY city
HAVING AVG(assets) > 200000
ORDER BY avg_assets DESC
```

### Test 4: Multiple GROUP BY Fields
```sql
SELECT city, is_active, COUNT(*) as count, AVG(assets) as avg_assets
FROM customers
GROUP BY city, is_active
HAVING COUNT(*) > 5
```

### Test 5: JOIN + GROUP BY + HAVING
```sql
SELECT cities.name, COUNT(customers.customer_id) as customer_count
FROM customers
INNER JOIN cities ON customers.city_id = cities.city_id
GROUP BY cities.name
HAVING COUNT(customers.customer_id) > 10
```

## Security Benefits

1. **SQL Injection Prevention**: Only validated aggregate functions allowed
2. **Clear Error Messages**: Invalid expressions caught early
3. **Extensibility**: Easy to add new functions to whitelist
4. **Consistency**: Same validation in SELECT and HAVING

## Next Steps (TDD Approach)

1. ✅ Design document reviewed and approved
2. **Write failing integration tests** (5 tests above)
3. **Implement `isValidAggregateExpression()` validator**
4. **Add `GroupBy` field and `buildGroupBy()` method**
5. **Split WHERE/HAVING into separate methods**
6. **Update `buildSelect()` with validation**
7. **Update `splitFilters()` and `CriterionToSqlClause()`**
8. **Make all tests pass**
9. **Test with MySQL and PostgreSQL**
10. **Update documentation**
11. **Create PR**

## Future Enhancements

- Add more aggregate functions: `GROUP_CONCAT`, `STRING_AGG`, `STDDEV`, `VARIANCE`
- Support window functions: `FIRST`, `LAST`, `ROW_NUMBER`
- PostgreSQL-specific features: `FILTER (WHERE ...)` clause
- Custom aggregate function support with additional validation

