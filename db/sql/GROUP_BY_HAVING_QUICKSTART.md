# GROUP BY and HAVING Quick Start Guide

A quick reference for using GROUP BY and HAVING clauses in the SQL query builder.

## Quick Examples

### Basic GROUP BY

```go
q := &QueryBuilder{
    Flavor:  "mysql",
    Table:   "customers",
    GroupBy: []string{"city_id"},
}
// SELECT * FROM `customers` GROUP BY `customers`.`city_id`
```

### GROUP BY with COUNT

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "count"},
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
}
// SELECT `customers`.`city_id`, COUNT(id) AS count 
// FROM `customers` GROUP BY `customers`.`city_id`
```

### GROUP BY with HAVING

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "COUNT(id)", Alias: "count"},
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
}
// SELECT `customers`.`city_id`, COUNT(id) AS count 
// FROM `customers` 
// GROUP BY `customers`.`city_id` 
// HAVING COUNT(id) > CAST(:filter_0_criterion_0_COUNT(id) AS DECIMAL(65,0))
```

### WHERE + GROUP BY + HAVING

```go
displays := []*data.Display{
    {Field: "city_id", Alias: ""},
    {Field: "AVG(assets)", Alias: "avg_assets"},
}

// WHERE: Filter rows before grouping
whereCriterion, _ := data.NewStringCriterion("is_active", data.CriterionOpEq, "1")
whereFilter := &data.Filter{
    Criteria: []data.Criterion{whereCriterion},
    Logic:    data.FilterLogicAnd,
}

// HAVING: Filter groups after aggregation
havingCriterion, _ := data.NewStringCriterion("AVG(assets)", data.CriterionOpGt, "50000")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "customers",
    Displays: displays,
    GroupBy:  []string{"city_id"},
    Filters:  []*data.Filter{whereFilter, havingFilter},
}
// SELECT `customers`.`city_id`, AVG(assets) AS avg_assets 
// FROM `customers` 
// WHERE CAST(`customers`.`is_active` AS CHAR) = CAST(:filter_0_criterion_0_is_active AS CHAR)
// GROUP BY `customers`.`city_id` 
// HAVING AVG(assets) > CAST(:filter_1_criterion_0_AVG(assets) AS DECIMAL(65,0))
```

## Supported Aggregate Functions

| Function | Description | Example |
|----------|-------------|---------|
| `COUNT(field)` | Count non-null values | `COUNT(id)` |
| `COUNT(*)` | Count all rows | `COUNT(*)` |
| `AVG(field)` | Calculate average | `AVG(assets)` |
| `SUM(field)` | Calculate sum | `SUM(revenue)` |
| `MAX(field)` | Find maximum | `MAX(created_at)` |
| `MIN(field)` | Find minimum | `MIN(price)` |

## Common Patterns

### Pattern 1: Count by Category

```go
displays := []*data.Display{
    {Field: "category", Alias: ""},
    {Field: "COUNT(*)", Alias: "total"},
}
q.Displays = displays
q.GroupBy = []string{"category"}
```

### Pattern 2: Average by Group

```go
displays := []*data.Display{
    {Field: "department", Alias: ""},
    {Field: "AVG(salary)", Alias: "avg_salary"},
}
q.Displays = displays
q.GroupBy = []string{"department"}
```

### Pattern 3: Filter Groups

```go
displays := []*data.Display{
    {Field: "product_id", Alias: ""},
    {Field: "SUM(quantity)", Alias: "total_sold"},
}

havingCriterion, _ := data.NewStringCriterion("SUM(quantity)", data.CriterionOpGt, "100")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

q.Displays = displays
q.GroupBy = []string{"product_id"}
q.Filters = []*data.Filter{havingFilter}
```

### Pattern 4: Multiple Aggregates

```go
displays := []*data.Display{
    {Field: "region", Alias: ""},
    {Field: "COUNT(id)", Alias: "customer_count"},
    {Field: "AVG(age)", Alias: "avg_age"},
    {Field: "SUM(purchases)", Alias: "total_purchases"},
}
q.Displays = displays
q.GroupBy = []string{"region"}
```

## Key Differences: WHERE vs HAVING

| Aspect | WHERE | HAVING |
|--------|-------|--------|
| **When** | Before grouping | After grouping |
| **Filters** | Individual rows | Groups |
| **Can use aggregates** | ❌ No | ✅ Yes |
| **Performance** | ✅ Faster (reduces rows early) | Slower (filters after grouping) |
| **Example** | `is_active = 1` | `COUNT(id) > 10` |

## Cheat Sheet

```go
// 1. Set up displays with aggregates
displays := []*data.Display{
    {Field: "group_field", Alias: ""},              // Non-aggregated field
    {Field: "COUNT(id)", Alias: "count"},           // Aggregate with alias
}

// 2. Create WHERE filter (optional - filters rows before grouping)
whereCriterion, _ := data.NewStringCriterion("field", data.CriterionOpEq, "value")
whereFilter := &data.Filter{
    Criteria: []data.Criterion{whereCriterion},
    Logic:    data.FilterLogicAnd,
}

// 3. Create HAVING filter (optional - filters groups after aggregation)
havingCriterion, _ := data.NewStringCriterion("COUNT(id)", data.CriterionOpGt, "10")
havingFilter := &data.Filter{
    Criteria: []data.Criterion{havingCriterion},
    Logic:    data.FilterLogicAnd,
}

// 4. Build query
q := &QueryBuilder{
    Flavor:   "mysql",
    Table:    "table_name",
    Displays: displays,
    GroupBy:  []string{"group_field"},              // Must include all non-aggregated fields
    Filters:  []*data.Filter{whereFilter, havingFilter},
    Limit:    1000,
}

// 5. Get SQL
sql := q.GetSql()
```

## For More Information

See [GROUP_BY_HAVING.md](./GROUP_BY_HAVING.md) for complete documentation including:
- Security considerations
- Best practices
- Troubleshooting
- Migration guide
- Advanced examples

