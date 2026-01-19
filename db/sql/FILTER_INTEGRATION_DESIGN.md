# Filter Integration Test Design

## Overview

This document describes the integration tests designed to prove that the query builder can use filters. These tests will help us wire the query builder to the filter system.

## Test Scenario

**Goal:** Select all customers that are active AND have assets greater than 100,000

**Filter Criteria:**
- `AND-is_active-eq-value-true`
- `AND-assets-gt-value-100000`

## Expected Results

Based on the test data in `mysql_init.sql` and `postgres_init.sql`, we have 40 total customers. Of these, **14 customers** meet the criteria (is_active=TRUE AND assets > 100000):

### From Amsterdam/Rotterdam (6 customers):
1. **CUS01** - Jan de Vries: 125,000 (active)
2. **CUS03** - Pieter Bakker: 250,000 (active)
3. **CUS07** - Daan de Jong: 310,000 (active)
4. **CUS12** - Eva de Groot: 145,000 (active)
5. **CUS15** - Max Jacobs: 420,000 (active)
6. **CUS17** - Sanne Dekker: 195,000 (active)

### From Other European Cities (8 customers):
7. **CUS21** - Marie Dubois (Paris): 112,000 (active)
8. **CUS22** - Pierre Martin (Paris): 178,000 (active)
9. **CUS25** - Oliver Smith (London): 285,000 (active)
10. **CUS27** - Carlos García (Madrid): 135,000 (active)
11. **CUS31** - Stefan Wagner (Vienna): 245,000 (active)
12. **CUS35** - Jordi Martínez (Barcelona): 125,000 (active)
13. **CUS37** - Jean Leroy (Paris): 198,000 (active)
14. **CUS39** - James Brown (London): 156,000 (active)

**Note:** CUS30 (Giulia Romano) has 105,000 in assets but is INACTIVE, so is excluded from results.

## Test Implementation

### MySQL Test: `TestMySQLWithFiltersActiveCustomersWithHighAssets`

```go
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
```

**Expected SQL:**
```sql
SELECT * FROM `customers` 
WHERE `customers`.`is_active` = :filter_0_criterion_0_is_active 
  AND `customers`.`assets` > :filter_0_criterion_1_assets 
LIMIT 50 OFFSET 0
```

**Expected Parameters:**
```go
{
    "filter_0_criterion_0_is_active": "true",
    "filter_0_criterion_1_assets": "100000"
}
```

### PostgreSQL Test: `TestPostgreSQLWithFiltersActiveCustomersWithHighAssets`

Same logic as MySQL test, but with PostgreSQL-specific SQL syntax:

**Expected SQL:**
```sql
SELECT * FROM "customers" 
WHERE "customers"."is_active" = :filter_0_criterion_0_is_active 
  AND "customers"."assets" > :filter_0_criterion_1_assets 
LIMIT 50 OFFSET 0
```

## Current Status

✅ **Tests Created:** Both MySQL and PostgreSQL tests are implemented in `integration_test.go`

❌ **Tests Failing:** The tests currently fail because the query builder's `buildWhere()` method is commented out in `query.go` (lines 77-78)

## Next Steps to Wire Filters

To make these tests pass, we need to:

1. **Uncomment and implement `buildWhere()` in `query.go`:**
   ```go
   func (q *QueryBuilder) buildWhere() string {
       if len(q.Filters) == 0 {
           return ""
       }
       
       clause, err := BuildFilterSql(q.Filters, q.FieldMap, q.Table, q.Flavor, false, "")
       if err != nil {
           // Handle error appropriately
           return ""
       }
       
       // Merge parameters into query builder
       for key, value := range clause.Parameters {
           q.Parameters[key] = value
       }
       
       return " " + clause.Statement
   }
   ```

2. **Update `build()` method to call `buildWhere()`:**
   ```go
   func (q *QueryBuilder) build() {
       sql := ""
       
       // Build SELECT clause
       sql = q.buildSelect()
       
       // Build FROM clause
       sql += q.buildFrom()
       
       // Build JOIN clauses
       sql += q.buildJoins()
       
       // Build filters (WHERE and HAVING) clause
       sql += q.buildWhere()  // <-- Uncomment this line
       
       // Build ORDER BY clause
       sql += q.buildSort()
       
       // Build LIMIT and OFFSET clauses
       sql += q.buildLimit()
       sql += q.buildOffset()
       
       q.Statement = sql
   }
   ```

3. **Execute the query with parameters** (currently commented out in tests)

4. **Verify the result count is 14**

## Benefits of This Design

1. **Proves filter integration works end-to-end** - from filter creation to SQL generation to query execution
2. **Tests real database queries** - not just SQL string generation
3. **Uses realistic test data** - 40 customers with varied profiles
4. **Tests both MySQL and PostgreSQL** - ensures cross-database compatibility
5. **Clear expected results** - we know exactly which 14 customers should be returned
6. **Foundation for more complex filters** - once this works, we can add tests for OR logic, nested filters, etc.

---

# Advanced Integration Test: JOINs + Filters + Field Mapping

## Overview

This advanced integration test demonstrates the query builder's ability to combine:
1. **Multiple JOINs** (customers → cities, customers → customers_profiles)
2. **Multiple filters** with different operators (contains, equals)
3. **Field mapping** for aliasing columns across joined tables
4. **Cross-database compatibility** (MySQL and PostgreSQL)

## Test Scenario

**Goal:** Select customers and cities (INNER JOIN) where:
- Customer bio includes "oper" (case-insensitive contains)
- Customer resides in Rotterdam
- Customer is active

**Additional Features:**
- Use field mapping to alias `date_of_birth` as `dob`
- Use field mapping to alias `cities.name` as `city_name`

## Filter Criteria

1. **bio CONTAINS "oper"** (case-insensitive)
   - Operator: `CriterionOpInci` (includes case-insensitive)
   - Field: `bio` (from `customers_profiles` table)
   - Value: `"oper"`

2. **cities.name EQUALS "Rotterdam"**
   - Operator: `CriterionOpEq` (equals)
   - Field: `cities.name` (from `cities` table)
   - Value: `"Rotterdam"`

3. **is_active EQUALS true**
   - Operator: `CriterionOpEq` (equals)
   - Field: `is_active` (from `customers` table)
   - Value: `"true"`

## Expected Result: 4 Customers

All active Rotterdam residents whose bio contains "oper" (case-insensitive):

**CUS16 - Lars van Leeuwen:**
- **City:** Rotterdam (CTY02)
- **Bio:** "Backend **develop**er building REST APIs with Java Spring." (contains "oper")
- **Active:** TRUE
- **Assets:** 68,000

**CUS17 - Sanne Dekker:**
- **City:** Rotterdam (CTY02)
- **Bio:** "Site reliability **operator** on-call for incident response." (contains "oper")
- **Active:** TRUE
- **Assets:** 195,000

**CUS18 - Thijs Brouwer:**
- **City:** Rotterdam (CTY02)
- **Bio:** "Embedded systems **develop**er programming IoT devices." (contains "oper")
- **Active:** TRUE
- **Assets:** 42,000

**CUS20 - Sem de Wit:**
- **City:** Rotterdam (CTY02)
- **Bio:** "Cloud **develop**er deploying serverless applications on AWS." (contains "oper")
- **Active:** TRUE
- **Assets:** 88,000

### Why 4 Customers?

**Rotterdam customers (5 total):**
1. **CUS16 - Lars van Leeuwen (active)** - Bio: "Backend **develop**er..." ✅ has "oper"
2. **CUS17 - Sanne Dekker (active)** - Bio: "Site reliability **operator**..." ✅ has "oper"
3. **CUS18 - Thijs Brouwer (active)** - Bio: "Embedded systems **develop**er..." ✅ has "oper"
4. CUS19 - Lotte Vermeer (INACTIVE) - Bio: "Database **operator**..." ❌ inactive (excluded)
5. **CUS20 - Sem de Wit (active)** - Bio: "Cloud **develop**er..." ✅ has "oper"

**Key Insight:** The substring "oper" appears in both "**oper**ator" and "devel**oper**", so all Rotterdam customers with developer or operator roles match the filter, except CUS19 who is inactive.

## Field Mapping Configuration

```go
q.FieldMap = map[string]string{
    "id":                     "customers",
    "first_name":             "customers",
    "last_name":              "customers",
    "date_of_birth":          "customers",
    "is_active":              "customers",
    "cities.name":            "cities",
    "bio":                    "customers_profiles",
}
```

**How Field Mapping Works:**
- Key: Logical field name (can include table prefix like `cities.name`)
- Value: Table name where the field resides
- The actual column name is extracted from the key (part after the last dot)

## Display Configuration

```go
d1 := data.NewDisplay("id")                           // customers.id
d2 := data.NewDisplay("first_name")                   // customers.first_name
d3 := data.NewDisplay("last_name")                    // customers.last_name
d4 := data.NewDisplay("date_of_birth", "dob")         // customers.date_of_birth AS dob
d5 := data.NewDisplay("cities.name", "city_name")     // cities.name AS city_name
d6 := data.NewDisplay("bio")                          // customers_profiles.bio
```

**Display Parameters:**
- First parameter: Field name (must match a key in FieldMap)
- Second parameter (optional): Alias for the SQL AS clause

## JOIN Configuration

```go
// Join customers with cities
joinCities := NewJoin("customers", "city_id", "cities", "id")

// Join customers with customers_profiles
joinProfiles := NewJoin("customers", "id", "customers_profiles", "customer_id")

q.Joins = []Join{joinCities, joinProfiles}
```

## Expected SQL Output

### MySQL:
```sql
SELECT `customers`.`id`,
       `customers`.`first_name`,
       `customers`.`last_name`,
       `customers`.`date_of_birth` AS dob,
       `cities`.`name` AS city_name,
       `customers_profiles`.`bio`
FROM `customers`
INNER JOIN `cities` ON `customers`.`city_id` = `cities`.`id`
INNER JOIN `customers_profiles` ON `customers`.`id` = `customers_profiles`.`customer_id`
WHERE `customers_profiles`.`bio` LIKE :filter_0_criterion_0_bio
  AND `cities`.`name` = :filter_0_criterion_1_cities_name
  AND `customers`.`is_active` = :filter_0_criterion_2_is_active
LIMIT 50 OFFSET 0
```

**Parameters:**
```go
{
    "filter_0_criterion_0_bio": "%oper%",
    "filter_0_criterion_1_cities_name": "Rotterdam",
    "filter_0_criterion_2_is_active": "true"
}
```

### PostgreSQL:
```sql
SELECT "customers"."id",
       "customers"."first_name",
       "customers"."last_name",
       "customers"."date_of_birth" AS dob,
       "cities"."name" AS city_name,
       "customers_profiles"."bio"
FROM "customers"
INNER JOIN "cities" ON "customers"."city_id" = "cities"."id"
INNER JOIN "customers_profiles" ON "customers"."id" = "customers_profiles"."customer_id"
WHERE "customers_profiles"."bio" ILIKE :filter_0_criterion_0_bio
  AND "cities"."name" = :filter_0_criterion_1_cities_name
  AND "customers"."is_active" = :filter_0_criterion_2_is_active
LIMIT 50 OFFSET 0
```

**Note:** PostgreSQL uses `ILIKE` for case-insensitive matching instead of `LIKE`.

## Test Implementation

### MySQL Test: `TestMySQLWithJoinAndFilters`

Located in `integration_test.go` (lines 859-995)

### PostgreSQL Test: `TestPostgreSQLWithJoinAndFilters`

Located in `integration_test.go` (lines 997-1130)

## Current Status

✅ **Tests Created:** Both MySQL and PostgreSQL tests are implemented
❌ **Tests Failing:** The tests currently fail because `buildWhere()` is not implemented
✅ **Test Data Ready:** All 4 expected customers (CUS16, CUS17, CUS18, CUS20) exist with the expected profiles

## What This Test Proves

1. **JOINs work correctly** - Combines data from 3 tables (customers, cities, customers_profiles)
2. **Filters work across joined tables** - Filters can reference fields from any joined table
3. **Field mapping works with JOINs** - Correctly maps fields to their source tables
4. **Display aliasing works** - Can rename columns in the SELECT clause
5. **Text search works** - Case-insensitive contains operator (`inci`)
6. **Cross-database compatibility** - Same logic works for MySQL and PostgreSQL with appropriate SQL syntax

## Benefits of This Advanced Test

1. **Real-world scenario** - Demonstrates a common use case (searching across related tables)
2. **Comprehensive coverage** - Tests multiple features working together
3. **Clear validation** - Expected result is exactly 1 customer with known attributes
4. **Proves field mapping** - Shows how to alias fields from different tables
5. **Foundation for complex queries** - Once this works, more complex scenarios become possible

