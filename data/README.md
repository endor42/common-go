# Data Package

A Go package providing filtering, sorting, and querying capabilities for data collections.

## Overview

This package offers three main components:

- **Criterion**: Individual filter conditions (e.g., "name equals Bob")
- **Sort**: Sorting specifications (e.g., "sort by price descending")
- **Filter**: Complex filter expressions combining multiple criteria

## Installation

```go
import "github.com/endor42/common-go/data"
```

## Quick Start

### Creating Filter Criteria

```go
// Find all people named Bob
c, _ := data.NewStringCriterion("name", data.CriterionOpEq, "Bob")
// Result: "AND-name-eq-value-Bob"

// Find all cars made by BMW
c, _ := data.NewStringCriterion("make", data.CriterionOpEq, "BMW")
// Result: "AND-make-eq-value-BMW"

// Find all products with price greater than 100
c, _ := data.NewStringCriterion("price", data.CriterionOpGt, "100")
// Result: "AND-price-gt-value-100"
```

### Creating Sorts

```go
// Sort by name (ascending)
s, _ := data.NewSort("name")
// Result: "name-ASC"

// Sort by price (descending - highest first)
s, _ := data.NewSortDesc("price")
// Result: "price-DESC"
```

### Combining Criteria with Filters

```go
// Find all BMWs with price less than 50000
filter := data.NewFilter()
filter.Criteria = []data.Criterion{
    data.NewStringCriterion("make", data.CriterionOpEq, "BMW"),
    data.NewStringCriterion("price", data.CriterionOpLt, "50000"),
}
// SQL equivalent: WHERE make = 'BMW' AND price < 50000
```

## String Format

All components use a hyphen-separated string format:

**Criterion**: `{logic}-{key}-{operator}-{type}-{value}`
- Example: `"AND-name-eq-value-Bob"`
- Example: `"OR-make-eq-value-BMW"`

**Sort**: `{field}-{direction}`
- Example: `"name-ASC"`
- Example: `"price-DESC"`

## Complete Operator Reference

### Quick Reference - All Operators

| Category | Operators | Description |
|----------|-----------|-------------|
| **Boolean** | `bool` | Boolean true/false comparison |
| **Equality** | `eq`, `eqi`, `ne`, `nei` | Equals and not equals (case sensitive/insensitive) |
| **Comparison** | `gt`, `ge`, `lt`, `le` | Greater than, less than, and equal variants |
| **Contains** | `inc`, `inci`, `ninc`, `ninci` | String contains/includes (case sensitive/insensitive) |
| **Prefix** | `begins`, `beginsi`, `nbegins`, `nbeginsi` | String starts with (case sensitive/insensitive) |
| **List** | `in`, `ini`, `nin`, `nini` | Value in/not in comma-separated list |
| **Regex** | `re` | Regular expression pattern matching |

**Total: 23 operators** covering all common filtering needs.

---

### Detailed Operator Reference

All available operators with detailed examples:

### Boolean Operators

| Operator | Description | Example | Use Case |
|----------|-------------|---------|----------|
| `bool` | Boolean comparison | `AND-active-bool-value-true` | Check if user is active |
| | | `AND-verified-bool-value-false` | Check if email is not verified |

### Equality Operators

| Operator | Case Sensitive | Description | Example | Use Case |
|----------|----------------|-------------|---------|----------|
| `eq` | ✅ Yes | Equals | `AND-name-eq-value-Bob` | Find user named "Bob" (exact match) |
| | | | `AND-make-eq-value-BMW` | Find BMW cars |
| | | | `AND-status-eq-value-active` | Find active records |
| `eqi` | ❌ No | Equals (case insensitive) | `AND-name-eqi-value-bob` | Find "Bob", "bob", "BOB" |
| | | | `AND-email-eqi-value-user@example.com` | Find email regardless of case |
| `ne` | ✅ Yes | Not equals | `AND-status-ne-value-deleted` | Exclude deleted records |
| | | | `AND-type-ne-value-admin` | Exclude admin users |
| `nei` | ❌ No | Not equals (case insensitive) | `AND-role-nei-value-guest` | Exclude "guest", "Guest", "GUEST" |

### Comparison Operators

| Operator | Description | Example | Use Case |
|----------|-------------|---------|----------|
| `gt` | Greater than | `AND-price-gt-value-100` | Products over $100 |
| | | `AND-age-gt-value-18` | Adults only |
| | | `AND-quantity-gt-value-0` | Items in stock |
| `ge` | Greater than or equal | `AND-rating-ge-value-4` | 4-star ratings and above |
| | | `AND-year-ge-value-2020` | Cars from 2020 onwards |
| `lt` | Less than | `AND-price-lt-value-50` | Budget items under $50 |
| | | `AND-age-lt-value-13` | Children under 13 |
| `le` | Less than or equal | `AND-discount-le-value-20` | Discounts up to 20% |
| | | `AND-bedrooms-le-value-3` | Properties with max 3 bedrooms |

### String Contains Operators

| Operator | Case Sensitive | Description | Example | Use Case |
|----------|----------------|-------------|---------|----------|
| `inc` | ✅ Yes | Includes/Contains | `AND-title-inc-value-Engineer` | Job titles containing "Engineer" |
| | | | `AND-description-inc-value-luxury` | Descriptions with "luxury" |
| `inci` | ❌ No | Includes (case insensitive) | `AND-title-inci-value-engineer` | Find "Engineer", "engineer", "ENGINEER" |
| | | | `AND-address-inci-value-street` | Addresses containing "street", "Street", etc. |
| `ninc` | ✅ Yes | Not includes | `AND-title-ninc-value-Junior` | Exclude junior positions |
| | | | `AND-description-ninc-value-deprecated` | Exclude deprecated items |
| `ninci` | ❌ No | Not includes (case insensitive) | `AND-title-ninci-value-intern` | Exclude "intern", "Intern", "INTERN" |

### String Prefix Operators

| Operator | Case Sensitive | Description | Example | Use Case |
|----------|----------------|-------------|---------|----------|
| `begins` | ✅ Yes | Begins with | `AND-name-begins-value-John` | Names starting with "John" |
| | | | `AND-sku-begins-value-PROD` | SKUs starting with "PROD" |
| | | | `AND-phone-begins-value-+1` | US phone numbers |
| `beginsi` | ❌ No | Begins with (case insensitive) | `AND-name-beginsi-value-john` | Find "John", "john", "JOHN" at start |
| | | | `AND-email-beginsi-value-admin` | Emails starting with "admin" |
| `nbegins` | ✅ Yes | Not begins with | `AND-name-nbegins-value-Test` | Exclude test accounts |
| | | | `AND-sku-nbegins-value-LEGACY` | Exclude legacy products |
| `nbeginsi` | ❌ No | Not begins with (case insensitive) | `AND-username-nbeginsi-value-temp` | Exclude temporary accounts |

### List Membership Operators

| Operator | Case Sensitive | Description | Example | Use Case |
|----------|----------------|-------------|---------|----------|
| `in` | ✅ Yes | In list (comma-separated) | `AND-color-in-value-Red,Blue,Green` | Specific colors only |
| | | | `AND-status-in-value-active,pending` | Active or pending status |
| | | | `AND-size-in-value-S,M,L` | Standard sizes |
| `ini` | ❌ No | In list (case insensitive) | `AND-color-ini-value-red,blue,green` | Colors regardless of case |
| | | | `AND-country-ini-value-usa,canada` | North American countries |
| `nin` | ✅ Yes | Not in list | `AND-status-nin-value-deleted,archived` | Exclude deleted or archived |
| | | | `AND-type-nin-value-spam,test` | Exclude spam and test records |
| `nini` | ❌ No | Not in list (case insensitive) | `AND-role-nini-value-guest,anonymous` | Exclude guest users |

### Regular Expression Operator

| Operator | Description | Example | Use Case |
|----------|-------------|---------|----------|
| `re` | Regular expression match | `AND-email-re-value-^[a-z]+@example\.com$` | Validate email format |
| | | `AND-phone-re-value-^\+1-\d{3}-\d{3}-\d{4}$` | US phone format |
| | | `AND-zipcode-re-value-^\d{5}(-\d{4})?$` | US ZIP code format |

### Field-to-Field Comparison

All operators above can be used for field-to-field comparison by using the `field` type instead of `value`:

| Example | Description | Use Case |
|---------|-------------|----------|
| `AND-startDate-lt-field-endDate` | Start date before end date | Validate date ranges |
| `AND-minPrice-le-field-maxPrice` | Min price ≤ max price | Validate price ranges |
| `AND-firstName-eq-field-lastName` | First name equals last name | Find matching names |
| `AND-email-eqi-field-confirmEmail` | Email matches confirmation | Validate email confirmation |

## Operator Usage Examples

### Example: E-commerce Product Search

```go
// Find products:
// - Category is "Electronics"
// - Price between $100 and $1000
// - Brand is Apple, Samsung, or Sony
// - In stock
// - Not refurbished

filter := data.NewFilter()
filter.Criteria = []data.Criterion{
    data.NewStringCriterion("category", data.CriterionOpEq, "Electronics"),
    data.NewStringCriterion("price", data.CriterionOpGe, "100"),
    data.NewStringCriterion("price", data.CriterionOpLe, "1000"),
    data.NewStringCriterion("brand", data.CriterionOpIn, "Apple,Samsung,Sony"),
    data.NewStringCriterion("inStock", data.CriterionOpBool, "true"),
    data.NewStringCriterion("condition", data.CriterionOpNe, "refurbished"),
}
```

### Example: User Search with Text Matching

```go
// Find users:
// - Email contains "gmail.com" (case insensitive)
// - Name begins with "John" (case insensitive)
// - Role is not "guest" or "anonymous"
// - Age 18 or older

filter := data.NewFilter()
filter.Criteria = []data.Criterion{
    data.NewStringCriterion("email", data.CriterionOpInci, "gmail.com"),
    data.NewStringCriterion("name", data.CriterionOpBeginsi, "John"),
    data.NewStringCriterion("role", data.CriterionOpNini, "guest,anonymous"),
    data.NewStringCriterion("age", data.CriterionOpGe, "18"),
}
```

### Example: Date Range Validation

```go
// Validate event:
// - Start date is before end date
// - Registration deadline is before start date
// - Capacity is greater than minimum required

filter := data.NewFilter()
filter.Criteria = []data.Criterion{
    data.NewStringCriterionField("startDate", data.CriterionOpLt, "endDate"),
    data.NewStringCriterionField("registrationDeadline", data.CriterionOpLt, "startDate"),
    data.NewStringCriterionField("capacity", data.CriterionOpGt, "minRequired"),
}
```

## Real-World Examples

### Example 1: Car Dealership Search

Find luxury cars: **(BMW OR Mercedes) AND (price > 40000) AND (year >= 2020)**

```go
// Create filter for luxury brands (BMW OR Mercedes)
luxuryBrands := data.Filter{
    Logic: data.FilterLogicUnion, // OR
    Criteria: []data.Criterion{
        data.NewStringCriterionOr("make", data.CriterionOpEq, "BMW"),
        data.NewStringCriterionOr("make", data.CriterionOpEq, "Mercedes"),
    },
}

// Create main filter combining all conditions
mainFilter := data.NewFilter() // AND logic by default
mainFilter.Filters = []data.Filter{luxuryBrands}
mainFilter.Criteria = []data.Criterion{
    data.NewStringCriterion("price", data.CriterionOpGt, "40000"),
    data.NewStringCriterion("year", data.CriterionOpGe, "2020"),
}

// Sort by price descending (most expensive first)
sort, _ := data.NewSortDesc("price")
```

**SQL Equivalent:**
```sql
WHERE (make = 'BMW' OR make = 'Mercedes') 
  AND price > 40000 
  AND year >= 2020
ORDER BY price DESC
```

### Example 2: Real Estate Search

Find properties: **(city = "New York" OR city = "Boston") AND (bedrooms >= 3) AND (price <= 1000000)**

```go
// Cities filter (New York OR Boston)
cities := data.Filter{
    Logic: data.FilterLogicUnion,
    Criteria: []data.Criterion{
        data.NewStringCriterionOr("city", data.CriterionOpEq, "New York"),
        data.NewStringCriterionOr("city", data.CriterionOpEq, "Boston"),
    },
}

// Main filter
propertyFilter := data.NewFilter()
propertyFilter.Filters = []data.Filter{cities}
propertyFilter.Criteria = []data.Criterion{
    data.NewStringCriterion("bedrooms", data.CriterionOpGe, "3"),
    data.NewStringCriterion("price", data.CriterionOpLe, "1000000"),
}

// Sort by price ascending (cheapest first)
sort, _ := data.NewSort("price")
```

**SQL Equivalent:**
```sql
WHERE (city = 'New York' OR city = 'Boston')
  AND bedrooms >= 3
  AND price <= 1000000
ORDER BY price ASC
```

### Example 3: Job Search

Find jobs: **(title contains "Engineer" OR title contains "Developer") AND (salary >= 100000) AND (remote = true)**

```go
// Job titles filter
jobTitles := data.Filter{
    Logic: data.FilterLogicUnion,
    Criteria: []data.Criterion{
        data.NewStringCriterionOr("title", data.CriterionOpInci, "Engineer"),
        data.NewStringCriterionOr("title", data.CriterionOpInci, "Developer"),
    },
}

// Main filter
jobFilter := data.NewFilter()
jobFilter.Filters = []data.Filter{jobTitles}
jobFilter.Criteria = []data.Criterion{
    data.NewStringCriterion("salary", data.CriterionOpGe, "100000"),
    data.NewStringCriterion("remote", data.CriterionOpEq, "true"),
}

// Sort by salary descending (highest paying first)
sort, _ := data.NewSortDesc("salary")
```

**SQL Equivalent:**
```sql
WHERE (title ILIKE '%Engineer%' OR title ILIKE '%Developer%')
  AND salary >= 100000
  AND remote = true
ORDER BY salary DESC
```

### Example 4: E-commerce Product Listing

Simple product filtering and sorting:

```go
// Find active products in stock
filter := data.NewFilter()
filter.Criteria = []data.Criterion{
    data.NewStringCriterion("status", data.CriterionOpEq, "active"),
    data.NewStringCriterion("inStock", data.CriterionOpEq, "true"),
}

// Show cheapest products first
sort, _ := data.NewSort("price")
```

## API Reference

### Criterion Constructors

| Constructor | Description | Example |
|-------------|-------------|---------|
| `NewStringCriterion(key, op, value)` | AND logic, value comparison | `NewStringCriterion("name", "eq", "Bob")` |
| `NewStringCriterionOr(key, op, value)` | OR logic, value comparison | `NewStringCriterionOr("color", "eq", "red")` |
| `NewStringCriterionField(key, op, field)` | AND logic, field comparison | `NewStringCriterionField("startDate", "lt", "endDate")` |
| `NewStringCriterionFieldOr(key, op, field)` | OR logic, field comparison | `NewStringCriterionFieldOr("firstName", "eq", "lastName")` |
| `NewStringCriterionFull(...)` | Full control over all parameters | For advanced use cases |
| `NewStringCriterionFromString(str)` | Parse from string | `NewStringCriterionFromString("AND-name-eq-value-Bob")` |

### Sort Constructors

| Constructor | Description | Example |
|-------------|-------------|---------|
| `NewSort(field)` | Ascending sort (default) | `NewSort("name")` |
| `NewSortAsc(field)` | Ascending sort (explicit) | `NewSortAsc("name")` |
| `NewSortDesc(field)` | Descending sort | `NewSortDesc("price")` |
| `NewSortWithDirection(field, dir)` | Custom direction | `NewSortWithDirection("age", "DESC")` |
| `NewSortFromString(str)` | Parse from string | `NewSortFromString("name-ASC")` |

### Filter Constructor

| Constructor | Description | Example |
|-------------|-------------|---------|
| `NewFilter()` | Create filter with AND logic | `filter := data.NewFilter()` |

## Case Sensitivity

Parsing is **case-insensitive** except for values:

```go
// These are equivalent (same criterion):
"AND-name-eq-value-Bob"
"and-NAME-EQ-value-Bob"

// These are different (different values):
"AND-name-eq-value-Bob"  // Bob
"AND-name-eq-value-bob"  // bob

// These are equivalent (same sort):
"name-ASC"
"name-asc"
```

## Validation

All constructors validate input and return errors for invalid data:

```go
// Valid
c, err := data.NewStringCriterion("name", data.CriterionOpEq, "Bob")
// err == nil

// Invalid operator
c, err := data.NewStringCriterion("name", "invalid", "Bob")
// err != nil: "invalid operator: invalid"

// Empty field
s, err := data.NewSort("")
// err != nil: "field cannot be empty"
```

## Helper Functions

Check validity of values:

```go
// Check if operator is valid
if data.IsValidCriterionOperator("eq") {
    // Valid operator
}

// Get all available operators
operators := data.GetAvailableCriterionOperators()
// Returns: ["bool", "eq", "eqi", "ne", "nei", ...]

// Check if sort direction is valid
if data.IsValidSortDirection("ASC") {
    // Valid direction
}

// Get all available directions
directions := data.GetAvailableSortDirections()
// Returns: ["ASC", "DESC"]
```

## Testing

Run tests:

```bash
go test ./data/...
```

Run tests with coverage:

```bash
go test ./data/... -cover
```

## License

Part of the endor42/common-go library.

