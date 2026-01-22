# Request Parameter Binding

This package provides helpers for binding and validating common HTTP query parameters used in REST APIs. All helpers follow a consistent pattern and support both framework-independent usage (via `*http.Request`) and Gin framework integration.

## Features

- ✅ **Framework Independent** - Core functions use `*http.Request`
- ✅ **Gin Integration** - Convenience wrappers for `*gin.Context`
- ✅ **Type Safety** - Strong typing with wrapper structs
- ✅ **Validation** - Built-in validation with contextual error messages
- ✅ **Default Values** - Support for default values when parameters are missing
- ✅ **Named Parameters** - Support for ordered parameters via names
- ✅ **Partial Error Handling** - Continue processing valid values even if some are invalid

## Available Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `limit` | Pagination | Maximum number of results to return |
| `offset` | Pagination | Number of results to skip |
| `sorts` | Sorting | Fields to sort by with direction (ASC/DESC) |
| `displays` | Field Selection | Fields to display with optional aliases |

---

## Limit

Extracts and validates the `limit` query parameter for pagination.

### Functions

```go
// Use default limit (100) and max limit (1000)
func LimitFromRequest(r *http.Request) (*Limit, error)

// Use custom default and max limit
func LimitFromRequestWithDefaults(r *http.Request, defaultLimit, maxLimit int) (*Limit, error)

// Gin convenience wrappers
func LimitFromGinContext(c *gin.Context) (*Limit, error)
func LimitFromGinContextWithDefaults(c *gin.Context, defaultLimit, maxLimit int) (*Limit, error)
```

### Constants

```go
const (
    DefaultLimit    = 100  // Default limit when not specified
    DefaultMaxLimit = 1000 // Default maximum limit
    NoMaxLimit      = 0    // No maximum limit
)
```

### Methods

```go
func (l *Limit) Value() int  // Get the limit value
```

### Examples

```go
// Basic usage with defaults
limit, err := request.LimitFromRequest(r)
if err != nil {
    log.Warn("Invalid limit parameter", zap.Error(err))
}
fmt.Printf("Limit: %d\n", limit.Value())

// Custom defaults
limit, err := request.LimitFromRequestWithDefaults(r, 50, 500)

// Gin integration
limit, err := request.LimitFromGinContext(c)

// No maximum limit
limit, err := request.LimitFromRequestWithDefaults(r, 100, request.NoMaxLimit)
```

### Query Examples

| Query | Result | Notes |
|-------|--------|-------|
| `?limit=50` | 50 | Valid limit |
| `?limit=2000` | 1000 | Capped at max (1000) |
| *(no limit)* | 100 | Uses default |
| `?limit=abc` | 100 | Invalid, uses default + error |
| `?limit=-10` | 100 | Negative, uses default + error |

---

## Offset

Extracts and validates the `offset` query parameter for pagination.

### Functions

```go
// Use default offset (0)
func OffsetFromRequest(r *http.Request) (*Offset, error)

// Use custom default offset
func OffsetFromRequestWithDefaults(r *http.Request, defaultOffset int) (*Offset, error)

// Gin convenience wrappers
func OffsetFromGinContext(c *gin.Context) (*Offset, error)
func OffsetFromGinContextWithDefaults(c *gin.Context, defaultOffset int) (*Offset, error)
```

### Constants

```go
const (
    DefaultOffset = 0  // Default offset when not specified
)
```

### Methods

```go
func (o *Offset) Value() int  // Get the offset value
```

### Examples

```go
// Basic usage
offset, err := request.OffsetFromRequest(r)
if err != nil {
    log.Warn("Invalid offset parameter", zap.Error(err))
}
fmt.Printf("Offset: %d\n", offset.Value())

// Custom default
offset, err := request.OffsetFromRequestWithDefaults(r, 10)

// Gin integration
offset, err := request.OffsetFromGinContext(c)
```

### Query Examples

| Query | Result | Notes |
|-------|--------|-------|
| `?offset=100` | 100 | Valid offset |
| `?offset=0` | 0 | Valid (start from beginning) |
| *(no offset)* | 0 | Uses default |
| `?offset=abc` | 0 | Invalid, uses default + error |
| `?offset=-10` | 0 | Negative, uses default + error |

---

## Sorts

Extracts and validates `sort[]` query parameters for sorting results.

### Functions

```go
// Extract sort parameters
func SortsFromRequest(r *http.Request) (*Sorts, error)

// Extract with default sorts
func SortsFromRequestWithDefaults(r *http.Request, defaultSorts []*data.Sort) (*Sorts, error)

// Gin convenience wrappers
func SortsFromGinContext(c *gin.Context) (*Sorts, error)
func SortsFromGinContextWithDefaults(c *gin.Context, defaultSorts []*data.Sort) (*Sorts, error)

// Convert directive string to Sort
func DirectiveToDataSort(directive string) (*data.Sort, error)
```

### Types

```go
type SortItem struct {
    Name string      // Name or index of the sort (for ordering)
    Sort *data.Sort  // The actual sort specification
}

type Sorts struct {
    items []*SortItem
}
```

### Methods

```go
func (s *Sorts) GetSorts() []*data.Sort     // Get slice of Sort objects
func (s *Sorts) GetItems() []*SortItem      // Get slice of SortItem with names
func (s *Sorts) IsEmpty() bool              // Check if empty
func (s *Sorts) Count() int                 // Get count
```

### Examples

```go
// Basic usage
sorts, err := request.SortsFromRequest(r)
if err != nil {
    log.Warn("Invalid sort parameters", zap.Error(err))
}

// Build SQL ORDER BY clause
for _, sort := range sorts.GetSorts() {
    fmt.Printf("ORDER BY %s %s\n", sort.Field, sort.Direction)
}

// With defaults
defaultSorts := []*data.Sort{
    data.NewSort("created_at"),  // ASC by default
    data.NewSortDesc("id"),
}
sorts, err := request.SortsFromRequestWithDefaults(r, defaultSorts)

// Gin integration
sorts, err := request.SortsFromGinContext(c)

// Access with names (for debugging/logging)
for _, item := range sorts.GetItems() {
    fmt.Printf("Sort[%s]: %s %s\n", item.Name, item.Sort.Field, item.Sort.Direction)
}
```

### Query Examples

| Query | Result | Notes |
|-------|--------|-------|
| `?sort[]=name-desc` | `[{name, DESC}]` | Hyphen separator |
| `?sort[]=name:desc` | `[{name, DESC}]` | Colon separator |
| `?sort[]=name` | `[{name, ASC}]` | Direction defaults to ASC |
| `?sort[]=name-desc&sort[]=price-asc` | `[{name, DESC}, {price, ASC}]` | Multiple sorts (order matters!) |
| `?sort[2]=name&sort[1]=price` | `[{price, ASC}, {name, ASC}]` | Named params ordered alphabetically (1, 2) |
| `?sort[]=created-at-desc` | `[{created-at, DESC}]` | Field with hyphens |
| `?sort[]=name-invalid` | `[]` | Invalid direction + error |
| *(no sort)* | `[]` or defaults | Empty or use defaults |

**Important:** The order of sorts matters in SQL! `ORDER BY name, price` is different from `ORDER BY price, name`. Use named parameters to control ordering explicitly.

---

## Displays

Extracts and validates `display[]` query parameters for field selection.

### Functions

```go
// Extract display parameters
func DisplaysFromRequest(r *http.Request) (*Displays, error)

// Extract with default displays
func DisplaysFromRequestWithDefaults(r *http.Request, defaultDisplays []*data.Display) (*Displays, error)

// Gin convenience wrappers
func DisplaysFromGinContext(c *gin.Context) (*Displays, error)
func DisplaysFromGinContextWithDefaults(c *gin.Context, defaultDisplays []*data.Display) (*Displays, error)

// Convert directive string to Display
func DirectiveToDataDisplay(directive string) (*data.Display, error)
```

### Types

```go
type DisplayItem struct {
    Name    string         // Name or index of the display (for ordering)
    Display *data.Display  // The actual display specification
}

type Displays struct {
    items []*DisplayItem
}
```

### Methods

```go
func (d *Displays) GetDisplays() []*data.Display  // Get slice of Display objects
func (d *Displays) GetItems() []*DisplayItem      // Get slice of DisplayItem with names
func (d *Displays) IsEmpty() bool                 // Check if empty
func (d *Displays) Count() int                    // Get count
```

### Examples

```go
// Basic usage
displays, err := request.DisplaysFromRequest(r)
if err != nil {
    log.Warn("Invalid display parameters", zap.Error(err))
}

// Build SELECT clause
fields := []string{}
for _, display := range displays.GetDisplays() {
    if display.Alias != "" {
        fields = append(fields, fmt.Sprintf("%s AS %s", display.Field, display.Alias))
    } else {
        fields = append(fields, display.Field)
    }
}
fmt.Printf("SELECT %s\n", strings.Join(fields, ", "))

// With defaults
defaultDisplays := []*data.Display{
    data.NewDisplay("id"),
    data.NewDisplay("name"),
    data.NewDisplay("email"),
}
displays, err := request.DisplaysFromRequestWithDefaults(r, defaultDisplays)

// Gin integration
displays, err := request.DisplaysFromGinContext(c)
```

### Query Examples

| Query | Result | Notes |
|-------|--------|-------|
| `?display[]=name` | `[{name, ""}]` | Field without alias |
| `?display[]=date_of_birth:dob` | `[{date_of_birth, "dob"}]` | Field with alias (colon) |
| `?display[]=date_of_birth-dob` | `[{date_of_birth, "dob"}]` | Field with alias (hyphen) |
| `?display[]=name&display[]=email` | `[{name, ""}, {email, ""}]` | Multiple fields |
| `?display[2]=name&display[1]=email` | `[{email, ""}, {name, ""}]` | Named params ordered (1, 2) |
| `?display[]=first_name` | `[{first_name, ""}]` | Field with underscores |
| `?display[]=` | `[]` | Empty directive + error |
| `?display[]=:alias` | `[]` | Empty field + error |
| *(no display)* | `[]` or defaults | Empty or use defaults |

---

## Complete Examples

### Example 1: Basic Pagination Handler

```go
func ListUsers(c *gin.Context) {
    // Extract pagination parameters
    limit, err := request.LimitFromGinContext(c)
    if err != nil {
        log.Warn("Invalid limit", zap.Error(err))
    }

    offset, err := request.OffsetFromGinContext(c)
    if err != nil {
        log.Warn("Invalid offset", zap.Error(err))
    }

    // Query database
    users, err := db.GetUsers(limit.Value(), offset.Value())
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, users)
}
```

### Example 2: Advanced Query with Sorting and Field Selection

```go
func ListPermissions(c *gin.Context) {
    // Extract all parameters
    limit, _ := request.LimitFromGinContext(c)
    offset, _ := request.OffsetFromGinContext(c)

    // Default sort by created_at DESC
    defaultSorts := []*data.Sort{data.NewSortDesc("created_at")}
    sorts, err := request.SortsFromGinContextWithDefaults(c, defaultSorts)
    if err != nil {
        log.Warn("Invalid sort parameters", zap.Error(err))
    }

    // Default display fields
    defaultDisplays := []*data.Display{
        data.NewDisplay("id"),
        data.NewDisplay("name"),
        data.NewDisplay("description"),
    }
    displays, err := request.DisplaysFromGinContextWithDefaults(c, defaultDisplays)
    if err != nil {
        log.Warn("Invalid display parameters", zap.Error(err))
    }

    // Build query
    query := buildQuery(displays, sorts, limit, offset)

    // Execute query
    results, err := db.Query(query)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, results)
}

func buildQuery(displays *request.Displays, sorts *request.Sorts, limit *request.Limit, offset *request.Offset) string {
    // Build SELECT clause
    fields := []string{}
    for _, d := range displays.GetDisplays() {
        if d.Alias != "" {
            fields = append(fields, fmt.Sprintf("%s AS %s", d.Field, d.Alias))
        } else {
            fields = append(fields, d.Field)
        }
    }

    // Build ORDER BY clause
    orderBy := []string{}
    for _, s := range sorts.GetSorts() {
        orderBy = append(orderBy, fmt.Sprintf("%s %s", s.Field, s.Direction))
    }

    query := fmt.Sprintf(
        "SELECT %s FROM permissions ORDER BY %s LIMIT %d OFFSET %d",
        strings.Join(fields, ", "),
        strings.Join(orderBy, ", "),
        limit.Value(),
        offset.Value(),
    )

    return query
}
```

### Example 3: Framework-Independent Usage

```go
func HandleRequest(w http.ResponseWriter, r *http.Request) {
    // Use standard library http.Request
    limit, err := request.LimitFromRequest(r)
    if err != nil {
        log.Warn("Invalid limit", zap.Error(err))
    }

    offset, err := request.OffsetFromRequest(r)
    if err != nil {
        log.Warn("Invalid offset", zap.Error(err))
    }

    sorts, err := request.SortsFromRequest(r)
    if err != nil {
        log.Warn("Invalid sorts", zap.Error(err))
    }

    displays, err := request.DisplaysFromRequest(r)
    if err != nil {
        log.Warn("Invalid displays", zap.Error(err))
    }

    // Use the parameters...
    results := fetchData(limit.Value(), offset.Value(), sorts.GetSorts(), displays.GetDisplays())

    json.NewEncoder(w).Encode(results)
}
```

---

## Error Handling

All functions follow a consistent error handling pattern:

### Partial Error Handling

For `sorts` and `displays`, invalid parameters are **skipped** and valid ones are **kept**:

```go
// Query: ?sort[]=name-desc&sort[]=invalid-bad&sort[]=price-asc
sorts, err := request.SortsFromRequest(r)

// err will contain: "invalid sort parameters: sort[000000001] (\"invalid-bad\"): invalid sort direction: BAD (must be ASC or DESC)"
// sorts will contain: [{name, DESC}, {price, ASC}]  <- valid sorts are kept!

if err != nil {
    log.Warn("Some sort parameters were invalid", zap.Error(err))
}

// You can still use the valid sorts
for _, sort := range sorts.GetSorts() {
    // Will iterate over name-desc and price-asc
}
```

### Error Messages

Error messages include context to help debugging:

```go
// Limit errors
"invalid limit parameter: must be a positive integer"
"invalid limit parameter: must be a positive integer (got: -10)"

// Offset errors
"invalid offset parameter: must be a non-negative integer"
"invalid offset parameter: must be a non-negative integer (got: -5)"

// Sort errors
"invalid sort parameters: sort[000000000] (\"\"): directive cannot be empty"
"invalid sort parameters: sort[000000001] (\"name-invalid\"): invalid sort direction: INVALID (must be ASC or DESC)"

// Display errors
"invalid display parameters: display[000000000] (\"\"): directive cannot be empty"
"invalid display parameters: display[abc] (\":alias\"): field cannot be empty"
```

### Default Behavior on Error

| Parameter | Error Behavior |
|-----------|----------------|
| `limit` | Returns default limit (100 or custom) + error |
| `offset` | Returns default offset (0 or custom) + error |
| `sorts` | Returns valid sorts only + error (or defaults if all invalid) |
| `displays` | Returns valid displays only + error (or defaults if all invalid) |

This ensures your application **always has valid values** to work with, even when users provide invalid input.

---

## Best Practices

### 1. Always Check Errors (But Don't Fail)

```go
// ✅ Good: Log warnings but continue
limit, err := request.LimitFromGinContext(c)
if err != nil {
    log.Warn("Invalid limit parameter", zap.Error(err))
    // Continue with default value
}

// ❌ Bad: Don't fail the request for invalid pagination
limit, err := request.LimitFromGinContext(c)
if err != nil {
    c.JSON(400, gin.H{"error": "Invalid limit"})
    return  // Too strict!
}
```

### 2. Use Defaults Wisely

```go
// ✅ Good: Provide sensible defaults
defaultSorts := []*data.Sort{
    data.NewSortDesc("created_at"),  // Most recent first
}
sorts, _ := request.SortsFromGinContextWithDefaults(c, defaultSorts)

// ✅ Good: Limit sensitive data by default
defaultDisplays := []*data.Display{
    data.NewDisplay("id"),
    data.NewDisplay("name"),
    // Don't include sensitive fields like "password_hash" by default
}
displays, _ := request.DisplaysFromGinContextWithDefaults(c, defaultDisplays)
```

### 3. Choose Appropriate Max Limits

```go
// ✅ Good: Different limits for different endpoints
func ListUsers(c *gin.Context) {
    // Users table is large, keep limit low
    limit, _ := request.LimitFromGinContextWithDefaults(c, 50, 500)
}

func ListRoles(c *gin.Context) {
    // Roles table is small, allow higher limit
    limit, _ := request.LimitFromGinContextWithDefaults(c, 100, request.NoMaxLimit)
}
```

### 4. Named vs Unnamed Parameters

```go
// Unnamed parameters (simpler for users)
// ?sort[]=name&sort[]=created_at
// Order is preserved as: 000000000, 000000001

// Named parameters (explicit control)
// ?sort[primary]=name&sort[secondary]=created_at
// Order is alphabetical: primary, secondary

// Use unnamed for most cases, named when order is critical
```

### 5. Validate Display Fields (Security)

```go
// ✅ Good: Whitelist allowed fields
allowedFields := map[string]bool{
    "id": true,
    "name": true,
    "email": true,
    // "password_hash": false  <- Never allow!
}

displays, _ := request.DisplaysFromGinContext(c)
for _, display := range displays.GetDisplays() {
    if !allowedFields[display.Field] {
        log.Warn("Attempted to access forbidden field", zap.String("field", display.Field))
        c.JSON(403, gin.H{"error": "Forbidden field"})
        return
    }
}
```

### 6. Performance Considerations

```go
// ✅ Good: Limit maximum offset to prevent expensive queries
const MaxOffset = 10000

offset, _ := request.OffsetFromGinContext(c)
if offset.Value() > MaxOffset {
    c.JSON(400, gin.H{
        "error": fmt.Sprintf("Offset too large (max: %d)", MaxOffset),
    })
    return
}

// Consider using cursor-based pagination for large datasets instead
```

---

## Testing

All parameter binding functions are thoroughly tested. See test files for examples:

- `limit_test.go` - 10 tests covering all limit scenarios
- `offset_test.go` - 7 tests covering all offset scenarios
- `sorts_test.go` - 21 tests covering sorts with named/unnamed parameters
- `displays_test.go` - 20 tests covering displays with named/unnamed parameters

**Total: 58 tests, all passing** ✅

---

## License

This package is part of the endor42/common-go library.

