# GROUP BY and HAVING Clause Integration Design

## Overview

This document outlines the design for adding GROUP BY and HAVING clause support to the SQL query builder. Currently, we have partial HAVING support through filters, but we lack GROUP BY functionality, which is essential for aggregate queries.

## Current State

### What We Have ✅
- **HAVING filter support**: Filters with `Key = "having"` are separated into HAVING clauses
- **Aggregate functions in criterion**: We can create criteria that reference aggregate functions
- **WHERE/HAVING split logic**: `splitFilters()` separates WHERE and HAVING filters

### What We're Missing ❌
- **GROUP BY clause**: No way to specify grouping columns
- **Aggregate function support in SELECT**: No explicit support for aggregate functions in the SELECT clause
- **Integration tests**: No tests demonstrating GROUP BY + HAVING together

## SQL HAVING Clause - Key Concepts

From W3Schools (https://www.w3schools.com/sql/sql_having.asp):

1. **HAVING is used with GROUP BY**: The HAVING clause filters groups created by GROUP BY
2. **WHERE filters rows, HAVING filters groups**: WHERE is applied before grouping, HAVING after
3. **HAVING works with aggregate functions**: COUNT(), SUM(), AVG(), MAX(), MIN()
4. **Typical pattern**:
   ```sql
   SELECT column_name(s), AGGREGATE_FUNCTION(column)
   FROM table_name
   WHERE condition
   GROUP BY column_name(s)
   HAVING AGGREGATE_FUNCTION(column) condition
   ORDER BY column_name(s);
   ```

## Design Proposal

### 1. Add GroupBy Field to QueryBuilder

```go
type QueryBuilder struct {
    Flavor     string
    Filters    []*data.Filter
    Sorts      []*data.Sort
    Displays   []*data.Display
    Table      string
    Joins      []Join
    Fields     []string
    FieldMap   map[string]string
    GroupBy    []string          // NEW: Fields to group by
    Limit      int
    Offset     int
    Statement  string
    Parameters map[string]string
    Logger     *zap.Logger
}
```

### 2. Add buildGroupBy() Method

```go
func (q *QueryBuilder) buildGroupBy() string {
    if len(q.GroupBy) == 0 {
        return ""
    }
    
    // Build GROUP BY clause with multiple fields
    groupFields := make([]string, 0, len(q.GroupBy))
    for _, field := range q.GroupBy {
        // Get the safe field name (with table qualification)
        fieldName := q.getSafeFieldName(field)
        groupFields = append(groupFields, fieldName)
    }
    
    return " GROUP BY " + strings.Join(groupFields, ", ")
}
```

### 3. Update build() Method

The SQL clause order should be:
```
SELECT ... FROM ... JOIN ... WHERE ... GROUP BY ... HAVING ... ORDER BY ... LIMIT ... OFFSET
```

Current order in `build()`:
1. SELECT
2. FROM
3. JOIN
4. WHERE/HAVING (combined in buildWhere)
5. ORDER BY
6. LIMIT
7. OFFSET

**Problem**: We currently combine WHERE and HAVING in `buildWhere()`, but they need to be separated with GROUP BY in between.

**Solution**: Split `buildWhere()` into `buildWhere()` and `buildHaving()`:

```go
func (q *QueryBuilder) build() {
    sql := ""
    sql = q.buildSelect()
    sql += q.buildFrom()
    sql += q.buildJoins()
    sql += q.buildWhere()      // WHERE clause only
    sql += q.buildGroupBy()    // NEW: GROUP BY clause
    sql += q.buildHaving()     // NEW: HAVING clause only
    sql += q.buildSort()
    sql += q.buildLimit()
    sql += q.buildOffset()
    q.Statement = sql
}
```

## Integration Test Design

Based on W3Schools examples, we'll create tests using our existing customer data.

### Test Data Analysis

Our test data has:
- **40 customers** across **3 cities** (Amsterdam, Rotterdam, London)
- **Assets** ranging from 50,000 to 500,000
- **is_active** field (true/false)

### Test 1: Basic GROUP BY with COUNT

**SQL Goal**:
```sql
SELECT city, COUNT(customer_id) as customer_count
FROM customers
GROUP BY city
```

**Expected Results**:
- Amsterdam: ~13-14 customers
- Rotterdam: ~13-14 customers  
- London: ~13-14 customers

**Go Test Code**:
```go
func TestMySQLGroupByWithCount(t *testing.T) {
    q := NewSqlQuery("customers")
    q.Flavor = FlavorMysql
    q.GroupBy = []string{"city"}
    
    // Add displays for SELECT clause
    cityDisplay := &data.Display{Field: "city", Alias: ""}
    countDisplay := &data.Display{Field: "COUNT(customer_id)", Alias: "customer_count"}
    q.Displays = []*data.Display{cityDisplay, countDisplay}
    
    expectedSQL := "SELECT `customers`.`city`, COUNT(customer_id) as customer_count FROM `customers` GROUP BY `customers`.`city` LIMIT 1000 OFFSET 0"
    
    actualSQL := q.GetSql()
    assert.Equal(t, expectedSQL, actualSQL)
}
```

### Test 2: GROUP BY with HAVING (Count Filter)

**SQL Goal**:
```sql
SELECT city, COUNT(customer_id) as customer_count
FROM customers
GROUP BY city
HAVING COUNT(customer_id) > 10
```

**Expected Results**: All 3 cities (each has >10 customers)

**Go Test Code**:
```go
func TestMySQLGroupByWithHaving(t *testing.T) {
    q := NewSqlQuery("customers")
    q.Flavor = FlavorMysql
    q.GroupBy = []string{"city"}

    // SELECT clause with validated aggregate function
    cityDisplay := &data.Display{Field: "city", Alias: ""}
    countDisplay := &data.Display{Field: "COUNT(customer_id)", Alias: "customer_count"}
    q.Displays = []*data.Display{cityDisplay, countDisplay}

    // HAVING clause - use aggregate expression as the criterion key
    havingFilter := data.NewFilter()
    // NEW APPROACH: Use the aggregate expression as the key
    havingCriterion, _ := data.NewStringCriterion("COUNT(customer_id)", data.CriterionOpGt, "10")
    havingFilter.Criteria = []data.Criterion{havingCriterion}
    q.Filters = []*data.Filter{havingFilter}

    expectedSQL := "SELECT `customers`.`city`, COUNT(customer_id) AS customer_count FROM `customers` GROUP BY `customers`.`city` HAVING COUNT(customer_id) > CAST(:filter_0_criterion_0_COUNT(customer_id) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

    actualSQL := q.GetSql()
    assert.Equal(t, expectedSQL, actualSQL)
}
```

### Test 3: WHERE + GROUP BY + HAVING

**SQL Goal**:
```sql
SELECT city, AVG(assets) as avg_assets
FROM customers
WHERE is_active = true
GROUP BY city
HAVING AVG(assets) > 200000
ORDER BY avg_assets DESC
```

**Expected Results**: Cities where active customers have average assets > 200,000

**Go Test Code**:
```go
func TestMySQLWhereGroupByHaving(t *testing.T) {
    q := NewSqlQuery("customers")
    q.Flavor = FlavorMysql
    q.GroupBy = []string{"city"}

    // SELECT clause with validated aggregate function
    cityDisplay := &data.Display{Field: "city", Alias: ""}
    avgDisplay := &data.Display{Field: "AVG(assets)", Alias: "avg_assets"}
    q.Displays = []*data.Display{cityDisplay, avgDisplay}

    // WHERE clause (filters rows before grouping)
    whereFilter := data.NewFilter()
    isActiveCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "true")
    whereFilter.Criteria = []data.Criterion{isActiveCriterion}

    // HAVING clause (filters groups after aggregation)
    // NEW APPROACH: Use the aggregate expression as the key
    havingFilter := data.NewFilter()
    avgCriterion, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "200000")
    havingFilter.Criteria = []data.Criterion{avgCriterion}

    q.Filters = []*data.Filter{whereFilter, havingFilter}

    // ORDER BY - can reference the alias from SELECT
    sort := &data.Sort{Field: "avg_assets", Direction: "DESC"}
    q.Sorts = []*data.Sort{sort}

    expectedSQL := "SELECT `customers`.`city`, AVG(assets) AS avg_assets FROM `customers` WHERE CAST(`customers`.`is_active` AS CHAR) = CAST(:filter_0_criterion_0_is_active AS CHAR) GROUP BY `customers`.`city` HAVING AVG(assets) > CAST(:filter_1_criterion_0_AVG(assets) AS DECIMAL(65,0)) ORDER BY avg_assets DESC LIMIT 1000 OFFSET 0"

    actualSQL := q.GetSql()
    assert.Equal(t, expectedSQL, actualSQL)
}
```

### Test 4: Multiple GROUP BY Fields

**SQL Goal**:
```sql
SELECT city, is_active, COUNT(*) as count, AVG(assets) as avg_assets
FROM customers
GROUP BY city, is_active
HAVING COUNT(*) > 5
```

**Expected Results**: Groups of city + is_active combinations with >5 customers

**Go Test Code**:
```go
func TestMySQLMultipleGroupByFields(t *testing.T) {
    q := NewSqlQuery("customers")
    q.Flavor = FlavorMysql
    q.GroupBy = []string{"city", "is_active"}

    // SELECT clause with multiple aggregate functions
    displays := []*data.Display{
        {Field: "city", Alias: ""},
        {Field: "is_active", Alias: ""},
        {Field: "COUNT(*)", Alias: "count"},        // Validated aggregate
        {Field: "AVG(assets)", Alias: "avg_assets"}, // Validated aggregate
    }
    q.Displays = displays

    // HAVING clause - use aggregate expression as key
    havingFilter := data.NewFilter()
    countCriterion, _ := data.NewStringCriterion("COUNT(*)", data.CriterionOpGt, "5")
    havingFilter.Criteria = []data.Criterion{countCriterion}
    q.Filters = []*data.Filter{havingFilter}

    expectedSQL := "SELECT `customers`.`city`, `customers`.`is_active`, COUNT(*) AS count, AVG(assets) AS avg_assets FROM `customers` GROUP BY `customers`.`city`, `customers`.`is_active` HAVING COUNT(*) > CAST(:filter_0_criterion_0_COUNT(*) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

    actualSQL := q.GetSql()
    assert.Equal(t, expectedSQL, actualSQL)
}
```

### Test 5: JOIN + GROUP BY + HAVING

**SQL Goal**:
```sql
SELECT cities.name, COUNT(customers.customer_id) as customer_count
FROM customers
INNER JOIN cities ON customers.city_id = cities.city_id
GROUP BY cities.name
HAVING COUNT(customers.customer_id) > 10
```

**Expected Results**: Cities with more than 10 customers

**Go Test Code**:
```go
func TestMySQLJoinGroupByHaving(t *testing.T) {
    q := NewSqlQuery("customers")
    q.Flavor = FlavorMysql

    // JOIN
    join := Join{
        Type: JoinTypeInner,
        Owner: JoinSide{
            Table: "customers",
            Field: "city_id",
        },
        Foreigner: JoinSide{
            Table: "cities",
            Field: "city_id",
        },
    }
    q.Joins = []Join{join}

    // Field mapping
    q.FieldMap = map[string]string{
        "name": "cities",
    }

    // GROUP BY
    q.GroupBy = []string{"name"}  // cities.name (will be qualified via FieldMap)

    // SELECT clause with validated aggregate
    displays := []*data.Display{
        {Field: "name", Alias: "city_name"},
        {Field: "COUNT(customers.customer_id)", Alias: "customer_count"},
    }
    q.Displays = displays

    // HAVING clause - use full aggregate expression as key
    havingFilter := data.NewFilter()
    countCriterion, _ := data.NewStringCriterion("COUNT(customers.customer_id)", data.CriterionOpGt, "10")
    havingFilter.Criteria = []data.Criterion{countCriterion}
    q.Filters = []*data.Filter{havingFilter}

    expectedSQL := "SELECT `cities`.`name` AS city_name, COUNT(customers.customer_id) AS customer_count FROM `customers` INNER JOIN `cities` ON `customers`.`city_id` = `cities`.`city_id` GROUP BY `cities`.`name` HAVING COUNT(customers.customer_id) > CAST(:filter_0_criterion_0_COUNT(customers.customer_id) AS DECIMAL(65,0)) LIMIT 1000 OFFSET 0"

    actualSQL := q.GetSql()
    assert.Equal(t, expectedSQL, actualSQL)
}
```

## Implementation Challenges

### Challenge 1: Aggregate Functions in Displays

Currently, `Display.Field` is treated as a simple field name. We need to support:
- `COUNT(customer_id)` or `COUNT(*)`
- `AVG(assets)`
- `SUM(assets)`
- `MAX(assets)`
- `MIN(assets)`

**Security Concern**: We cannot blindly accept any expression with parentheses, as this could lead to SQL injection or invalid SQL.

**Solution**: Create a whitelist of allowed aggregate functions and validate expressions.

#### Step 1: Define Allowed Aggregate Functions

```go
// Supported aggregate functions
var supportedAggregateFunctions = []string{
    "COUNT",
    "AVG",
    "SUM",
    "MAX",
    "MIN",
}
```

#### Step 2: Create Aggregate Function Validator

```go
// isValidAggregateExpression checks if an expression is a valid aggregate function call.
// It validates that:
// 1. The expression matches the pattern: FUNCTION(field) or FUNCTION(*)
// 2. The function is in the whitelist of supported aggregate functions
// 3. The field name (if not *) contains only valid characters
//
// Examples:
//   - "COUNT(customer_id)" → true
//   - "COUNT(*)" → true
//   - "AVG(assets)" → true
//   - "INVALID(field)" → false
//   - "COUNT(customer_id); DROP TABLE" → false
func isValidAggregateExpression(expr string) bool {
    // Trim whitespace
    expr = strings.TrimSpace(expr)

    // Check if expression contains parentheses
    if !strings.Contains(expr, "(") || !strings.Contains(expr, ")") {
        return false
    }

    // Extract function name and argument
    openParen := strings.Index(expr, "(")
    closeParen := strings.LastIndex(expr, ")")

    if openParen == -1 || closeParen == -1 || closeParen <= openParen {
        return false
    }

    functionName := strings.ToUpper(strings.TrimSpace(expr[:openParen]))
    argument := strings.TrimSpace(expr[openParen+1 : closeParen])

    // Check if there's anything after the closing parenthesis (potential SQL injection)
    if closeParen < len(expr)-1 {
        remainder := strings.TrimSpace(expr[closeParen+1:])
        if remainder != "" {
            return false
        }
    }

    // Validate function name is in whitelist
    isValidFunction := false
    for _, validFunc := range supportedAggregateFunctions {
        if functionName == validFunc {
            isValidFunction = true
            break
        }
    }

    if !isValidFunction {
        return false
    }

    // Validate argument
    // Allow "*" for COUNT(*)
    if argument == "*" {
        return functionName == "COUNT"
    }

    // Validate field name contains only alphanumeric, underscore, dot (for table.field)
    // This prevents SQL injection
    validFieldPattern := regexp.MustCompile(`^[a-zA-Z0-9_\.]+$`)
    return validFieldPattern.MatchString(argument)
}
```

#### Step 3: Update buildSelect() with Validation

```go
func (q *QueryBuilder) buildSelect() string {
    if len(q.Displays) > 0 {
        fields := make([]string, 0, len(q.Displays))
        for _, display := range q.Displays {
            var fieldName string

            // Check if field is an aggregate function
            if isValidAggregateExpression(display.Field) {
                // Valid aggregate expression - use as-is (don't quote or qualify)
                fieldName = display.Field
            } else if strings.Contains(display.Field, "(") {
                // Contains parentheses but not a valid aggregate - log error and skip
                if q.Logger != nil {
                    q.Logger.Error("Invalid aggregate expression in display",
                        zap.String("expression", display.Field),
                    )
                }
                continue // Skip this field
            } else {
                // Regular field - quote and qualify
                fieldName = q.getSafeFieldName(display.Field)
            }

            // Add alias if present
            if display.Alias != "" {
                fieldName += " AS " + display.Alias
            }

            fields = append(fields, fieldName)
        }

        if len(fields) == 0 {
            // Fallback to * if all displays were invalid
            return "SELECT *"
        }

        return "SELECT " + strings.Join(fields, ", ")
    }
    return "SELECT " + strings.Join(q.Fields, ", ")
}
```

### Challenge 2: HAVING Criterion Field

Currently, HAVING filters use `Key = "having"`, but the actual aggregate expression is lost. We need a way to specify:
- `COUNT(customer_id) > 10`
- `AVG(assets) > 200000`

**Current approach**: The criterion key is "having" and the value is the threshold.

**Problem**: We don't know WHICH aggregate function to use.

**Proposed Solution**: Use the criterion key to specify the full aggregate expression with validation:

```go
// Instead of:
havingCriterion, _ := data.NewStringCriterion("having", data.CriterionOpGt, "10")

// Use:
havingCriterion, _ := data.NewStringCriterion("COUNT(customer_id)", data.CriterionOpGt, "10")
```

#### Update splitFilters() with Validation

```go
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
```

#### Update CriterionToSqlClause to Handle Aggregate Expressions

When building the SQL for a HAVING criterion, we need to use the aggregate expression as the field name:

```go
// In criterion.go, update the logic to handle aggregate expressions
func CriterionToSqlClause(criterion data.Criterion, fieldMap map[string]string, defaultTable string, flavor string, placeholder string, useCollation bool, castType string) (*SqlClause, error) {
    key := criterion.GetKey()

    // Check if this is an aggregate expression
    if isValidAggregateExpression(key) {
        // Use the aggregate expression as-is (don't quote or qualify)
        fieldName := key

        // Build the SQL clause based on operator
        // ... (rest of the logic remains the same)
    } else if key == "having" {
        // Legacy support: key = "having"
        // This is problematic because we don't know which aggregate to use
        // Log a warning and skip
        return nil, fmt.Errorf("criterion with key 'having' must specify aggregate expression (e.g., 'COUNT(customer_id)')")
    } else {
        // Regular field - quote and qualify
        fieldName := GetSafeFieldName(key, fieldMap, defaultTable, flavor)
        // ... (rest of the logic)
    }
}
```

## Aggregate Function Validation - Security Benefits

By implementing strict validation of aggregate functions, we gain:

1. **SQL Injection Prevention**: Only whitelisted functions with validated arguments are allowed
2. **Clear Error Messages**: Invalid expressions are caught early with helpful error messages
3. **Extensibility**: Easy to add new aggregate functions to the whitelist
4. **Consistency**: Same validation logic used in both SELECT and HAVING clauses

### Supported Aggregate Functions (Initial List)

```go
var supportedAggregateFunctions = []string{
    "COUNT",   // COUNT(*) or COUNT(field)
    "AVG",     // AVG(field)
    "SUM",     // SUM(field)
    "MAX",     // MAX(field)
    "MIN",     // MIN(field)
}
```

### Future Extensions

Additional aggregate functions can be added later:
- `GROUP_CONCAT` / `STRING_AGG` (MySQL / PostgreSQL)
- `STDDEV` / `VARIANCE` (statistical functions)
- `FIRST` / `LAST` (window functions)
- Custom aggregate functions (with additional validation)

## PostgreSQL Considerations

PostgreSQL has the same GROUP BY and HAVING syntax as MySQL, so our implementation should work for both dialects.

**Differences to note**:
- PostgreSQL requires all non-aggregated SELECT fields to be in GROUP BY
- PostgreSQL supports `FILTER (WHERE ...)` clause on aggregates (future enhancement)

## Summary

To fully support GROUP BY and HAVING, we need:

1. ✅ **Add `GroupBy []string` field** to QueryBuilder
2. ✅ **Implement `buildGroupBy()` method**
3. ✅ **Split `buildWhere()` into separate WHERE and HAVING methods**
4. ✅ **Update `build()` to call methods in correct order**
5. ✅ **Create aggregate function validator** with whitelist
6. ✅ **Enhance `buildSelect()` to handle validated aggregate functions**
7. ✅ **Update `splitFilters()` to detect aggregate expressions**
8. ✅ **Update `CriterionToSqlClause()` to handle aggregate fields**
9. ✅ **Write comprehensive integration tests**

## Implementation Files to Modify

1. **`query.go`**:
   - Add `GroupBy []string` field
   - Implement `buildGroupBy()` method
   - Split `buildWhere()` into `buildWhere()` and `buildHaving()`
   - Update `build()` method order
   - Update `buildSelect()` with aggregate validation

2. **`filter.go`**:
   - Update `splitFilters()` to use `isHavingCriterion()`
   - Implement `isHavingCriterion()` function

3. **`criterion.go`**:
   - Update `CriterionToSqlClause()` to handle aggregate expressions

4. **`utils.go`** (new functions):
   - `isValidAggregateExpression()` - validates aggregate function calls
   - `supportedAggregateFunctions` - whitelist of allowed functions

5. **`integration_test.go`**:
   - Add 5 new integration tests for GROUP BY + HAVING

## Test Data Requirements

Our existing test data (40 customers across 3 cities) is sufficient for testing:
- Basic GROUP BY with COUNT
- GROUP BY with HAVING filters
- WHERE + GROUP BY + HAVING combinations
- Multiple GROUP BY fields
- JOIN + GROUP BY + HAVING

## Next Steps

1. ✅ Review this design document
2. **Implement in TDD approach**:
   - Write failing integration tests first
   - Implement `isValidAggregateExpression()` validator
   - Add `GroupBy` field and `buildGroupBy()` method
   - Split WHERE/HAVING into separate methods
   - Update `buildSelect()` with validation
   - Update `splitFilters()` and `CriterionToSqlClause()`
   - Make all tests pass
3. Test with both MySQL and PostgreSQL
4. Update documentation and examples
5. Create PR with comprehensive changes

