# Validation Package

Field validation for request parameter binding (sorts, filters, displays).

## Overview

The validation package provides field whitelisting and validation to prevent:
- SQL injection through field names
- Exposure of internal/sensitive fields
- Invalid field references
- Typos in field names

## Features

- ✅ **Simple Mode**: Quick field list validation
- ✅ **Advanced Mode**: Fine-grained control (sortable, filterable, displayable)
- ✅ **Field Aliases**: Support alternative field names
- ✅ **Case Sensitivity**: Configurable case-sensitive or case-insensitive matching
- ✅ **Detailed Error Messages**: Actionable error messages for clients
- ✅ **High Performance**: O(1) field lookups using maps

---

## Quick Start

### Simple Mode (All Fields Allowed for All Operations)

```go
import "github.com/endor42/common-go/data/validation"

// Define allowed fields for a User resource
userValidator := validation.NewValidator([]string{
    "id",
    "name",
    "email",
    "created_at",
    "updated_at",
}, true) // case-sensitive

// Validate a sort field
if err := userValidator.ValidateSortField("name", 0); err != nil {
    // Returns: sort[0] failed validation: part 1 (field) must be one of created_at, email, id, name, updated_at, "invalid_field" given instead
    return err
}

// Validate a filter field
if err := userValidator.ValidateFilterField("email", "users", 0); err != nil {
    // Returns: filter "users" failed validation: criterion with index 0 failed validation: part 2 (field) must be one of created_at, email, id, name, updated_at, "invalid_field" given instead
    return err
}

// Validate a display field
if err := userValidator.ValidateDisplayField("id", 0); err != nil {
    return err
}
```

### Advanced Mode (Fine-Grained Control)

```go
import "github.com/endor42/common-go/data/validation"

// Define validator with fine-grained control
userValidator := validation.NewValidatorWithConfig([]*validation.FieldConfig{
    {
        Name:        "id",
        Sortable:    true,
        Filterable:  true,
        Displayable: true,
    },
    {
        Name:        "name",
        Aliases:     []string{"full_name", "username"}, // Support aliases
        Sortable:    true,
        Filterable:  true,
        Displayable: true,
    },
    {
        Name:        "email",
        Sortable:    false, // Cannot sort by email
        Filterable:  true,
        Displayable: true,
    },
    {
        Name:        "password_hash",
        Sortable:    false,
        Filterable:  false,
        Displayable: false, // Never expose password hash
    },
    {
        Name:        "created_at",
        Sortable:    true,
        Filterable:  true,
        Displayable: true,
    },
}, true) // case-sensitive

// Validate sort field
if err := userValidator.ValidateSortField("email", 0); err != nil {
    // Returns: sort[0] failed validation: field "email" exists but is not sortable. Sortable fields are: created_at, id, name
    return err
}

// Validate filter field with alias
if err := userValidator.ValidateFilterField("full_name", "users", 0); err != nil {
    return err // No error - alias "full_name" is valid for "name"
}

// Validate display field
if err := userValidator.ValidateDisplayField("password_hash", 0); err != nil {
    // Returns: display[0] failed validation: field "password_hash" exists but is not displayable. Displayable fields are: created_at, email, id, name
    return err
}
```

---

## API Reference

### Types

#### `FieldValidator` Interface

```go
type FieldValidator interface {
    GetFields() []string
    GetSortableFields() []string
    GetFilterableFields() []string
    GetDisplayableFields() []string
    
    IsValid(field string) bool
    IsValidForSort(field string) bool
    IsValidForFilter(field string) bool
    IsValidForDisplay(field string) bool
    
    ValidateSortField(field string, sortIndex int) error
    ValidateFilterField(field string, filterName string, criterionIndex int) error
    ValidateDisplayField(field string, displayIndex int) error
}
```

#### `FieldConfig` Struct

```go
type FieldConfig struct {
    Name        string   // Primary field name
    Aliases     []string // Alternative names (optional)
    Sortable    bool     // Can be used in sorts (default: true)
    Filterable  bool     // Can be used in filters (default: true)
    Displayable bool     // Can be used in displays (default: true)
}
```

### Functions

#### `NewValidator(fields []string, caseSensitive bool) *Validator`

Creates a new validator in simple mode. All fields are sortable, filterable, and displayable.

**Parameters:**
- `fields`: List of allowed field names
- `caseSensitive`: If true, field names must match exactly; if false, case-insensitive

**Example:**
```go
validator := validation.NewValidator([]string{"id", "name", "email"}, true)
```

#### `NewValidatorWithConfig(configs []*FieldConfig, caseSensitive bool) *Validator`

Creates a new validator in advanced mode with fine-grained control.

**Parameters:**
- `configs`: List of field configurations
- `caseSensitive`: If true, field names must match exactly; if false, case-insensitive

**Example:**
```go
validator := validation.NewValidatorWithConfig([]*validation.FieldConfig{
    {Name: "id", Sortable: true, Filterable: true, Displayable: true},
    {Name: "password", Sortable: false, Filterable: false, Displayable: false},
}, true)
```

---

## Error Messages

The validator provides detailed, actionable error messages:

### Sort Field Validation

**Invalid field:**
```
sort[0] failed validation: part 1 (field) must be one of created_at, email, id, name, "invalid_field" given instead
```

**Field exists but not sortable:**
```
sort[1] failed validation: field "email" exists but is not sortable. Sortable fields are: created_at, id, name
```

### Filter Field Validation

**Invalid field:**
```
filter "cars" failed validation: criterion with index 1 failed validation: part 2 (field) must be one of created_at, email, id, name, "invalid_field" given instead
```

**Field exists but not filterable:**
```
filter "users" failed validation: criterion with index 0 failed validation: field "password_hash" exists but is not filterable. Filterable fields are: created_at, email, id, name
```

### Display Field Validation

**Invalid field:**
```
display[2] failed validation: part 1 (field) must be one of created_at, email, id, name, "invalid_field" given instead
```

**Field exists but not displayable:**
```
display[0] failed validation: field "password_hash" exists but is not displayable. Displayable fields are: created_at, email, id, name
```

---

## Integration with Request Package

The validation package integrates seamlessly with the `data/request` package. All request binding functions accept an optional `validator` parameter for automatic field validation during parsing.

### Quick Integration Example

```go
import (
    "net/http"
    "github.com/endor42/common-go/data/request"
    "github.com/endor42/common-go/data/validation"
)

// Create validator for User resource (package-level)
var userValidator = validation.NewValidator([]string{
    "id", "name", "email", "created_at", "updated_at",
}, false) // case-insensitive

func ListUsersHandler(w http.ResponseWriter, r *http.Request) {
    // Parse and validate sorts in one call
    sorts, err := request.SortsFromRequestWithDefaults(r, nil, userValidator)
    if err != nil {
        // Error includes detailed validation message
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Parse and validate displays in one call
    displays, err := request.DisplaysFromRequestWithDefaults(r, nil, userValidator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Parse and validate filters in one call
    filters, err := request.FiltersFromRequestWithDefaults(r, nil, userValidator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // All validations passed - safe to use in SQL query
    // ...
}
```

### Integration API

All request binding functions now accept an optional `validator` parameter:

```go
// Sorts
func SortsFromRequestWithDefaults(r *http.Request, defaultSorts []*data.Sort, validator validation.FieldValidator) (*Sorts, error)
func SortsFromGinContextWithDefaults(c *gin.Context, defaultSorts []*data.Sort, validator validation.FieldValidator) (*Sorts, error)

// Displays
func DisplaysFromRequestWithDefaults(r *http.Request, defaultDisplays []*data.Display, validator validation.FieldValidator) (*Displays, error)
func DisplaysFromGinContextWithDefaults(c *gin.Context, defaultDisplays []*data.Display, validator validation.FieldValidator) (*Displays, error)

// Filters
func FiltersFromRequestWithDefaults(r *http.Request, defaultFilters map[string]*data.Filter, validator validation.FieldValidator) (*Filters, error)
func FiltersFromGinContextWithDefaults(c *gin.Context, defaultFilters map[string]*data.Filter, validator validation.FieldValidator) (*Filters, error)
```

**Parameters:**
- `validator`: Optional field validator. Pass `nil` to skip validation (backward compatible)

**Behavior:**
- If `validator` is `nil`, no field validation is performed (existing behavior)
- If `validator` is provided, each field is validated during parsing
- Validation errors are returned immediately with detailed context
- Invalid fields are skipped (partial error handling)

### Advanced Integration Example

```go
package handlers

import (
    "net/http"
    "github.com/endor42/common-go/data"
    "github.com/endor42/common-go/data/request"
    "github.com/endor42/common-go/data/validation"
)

// Define validators at package level
var (
    // Simple validator - all fields allowed for all operations
    userValidator = validation.NewValidator([]string{
        "id", "name", "email", "created_at", "updated_at",
    }, false)

    // Advanced validator - fine-grained control
    productValidator = validation.NewValidatorWithConfig([]*validation.FieldConfig{
        {Name: "id", Sortable: true, Filterable: true, Displayable: true},
        {Name: "name", Sortable: true, Filterable: true, Displayable: true},
        {Name: "price", Sortable: true, Filterable: true, Displayable: true},
        {Name: "cost", Sortable: false, Filterable: false, Displayable: false}, // Internal only
        {Name: "created_at", Sortable: true, Filterable: true, Displayable: true},
    }, false)
)

func ListUsersHandler(w http.ResponseWriter, r *http.Request) {
    // Default sort: created_at DESC
    defaultSorts := []*data.Sort{
        {Field: "created_at", Direction: "DESC"},
    }

    // Parse with defaults and validation
    sorts, err := request.SortsFromRequestWithDefaults(r, defaultSorts, userValidator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    displays, err := request.DisplaysFromRequestWithDefaults(r, nil, userValidator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    filters, err := request.FiltersFromRequestWithDefaults(r, nil, userValidator)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // All validations passed - build and execute query
    // ...
}
```

### Error Message Examples

When validation fails, detailed error messages are returned:

**Invalid sort field:**
```
Request: ?sort[]=invalid_field-asc

Error: invalid sort parameters: sort[0] failed validation: part 1 (field) must be one of created_at, email, id, name, updated_at, "invalid_field" given instead
```

**Invalid filter field:**
```
Request: ?filters[users][]=and-password-eq-value-secret

Error: invalid filter parameters: filter "users" failed validation: criterion with index 0 failed validation: part 2 (field) must be one of created_at, email, id, name, updated_at, "password" given instead
```

**Field exists but not sortable:**
```
Request: ?sort[]=email-asc

Error (with advanced validator): invalid sort parameters: sort[0] failed validation: field "email" exists but is not sortable. Sortable fields are: created_at, id, name
```

---

## Best Practices

### 1. Define Validators at Package Level

```go
package handlers

import "github.com/endor42/common-go/data/validation"

var (
    userValidator = validation.NewValidator([]string{
        "id", "name", "email", "created_at", "updated_at",
    }, false)

    productValidator = validation.NewValidatorWithConfig([]*validation.FieldConfig{
        {Name: "id", Sortable: true, Filterable: true, Displayable: true},
        {Name: "name", Sortable: true, Filterable: true, Displayable: true},
        {Name: "price", Sortable: true, Filterable: true, Displayable: true},
        {Name: "cost", Sortable: false, Filterable: false, Displayable: false}, // Internal only
    }, false)
)
```

### 2. Use Case-Insensitive Matching for User-Facing APIs

```go
// Allows "ID", "id", "Id" to all match
validator := validation.NewValidator(fields, false)
```

### 3. Restrict Sensitive Fields

```go
validator := validation.NewValidatorWithConfig([]*validation.FieldConfig{
    {Name: "password_hash", Sortable: false, Filterable: false, Displayable: false},
    {Name: "api_key", Sortable: false, Filterable: false, Displayable: false},
    {Name: "internal_notes", Sortable: false, Filterable: false, Displayable: false},
}, false)
```

### 4. Use Aliases for Backward Compatibility

```go
validator := validation.NewValidatorWithConfig([]*validation.FieldConfig{
    {
        Name:    "created_at",
        Aliases: []string{"createdAt", "created", "date_created"}, // Support multiple formats
    },
}, false)
```

### 5. Validate Early in Request Pipeline

```go
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
    // Parse and validate immediately
    sorts, err := request.SortsFromRequest(r)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Validate before any database operations
    for i, sortItem := range sorts.Items {
        if err := h.validator.ValidateSortField(sortItem.Field, i); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
    }

    // Now safe to use in SQL query
    // ...
}
```

---

## Performance Considerations

- **O(1) Field Lookups**: Uses map-based lookups for constant-time field validation
- **Minimal Allocations**: Reuses validator instances across requests
- **No Reflection**: Direct field access without reflection overhead
- **Lazy Evaluation**: Only validates fields that are actually used

---

## Testing

Run tests:

```bash
cd data/validation
go test -v
```

Run benchmarks:

```bash
cd data/validation
go test -bench=. -benchmem
```

---

## License

Part of the endor42/common-go library.

