package request

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/endor42/common-go/data"
	"github.com/endor42/common-go/data/validation"
	"github.com/gin-gonic/gin"
)

// FilterItem represents a single named filter with its criteria
type FilterItem struct {
	Name   string       // Name or index of the filter (for ordering)
	Filter *data.Filter // The actual filter with criteria
}

// Filters represents a collection of named filters
type Filters struct {
	items []*FilterItem
}

// GetFilters returns the slice of Filter objects (without names)
// This matches the pattern of GetSorts() and GetDisplays() and is the format
// expected by most repository layers that need []*data.Filter
func (f *Filters) GetFilters() []*data.Filter {
	filters := make([]*data.Filter, len(f.items))
	for i, item := range f.items {
		filters[i] = item.Filter
	}
	return filters
}

// GetFiltersMap returns a map of filter names to Filter objects
// Use this when you need to access filters by name
func (f *Filters) GetFiltersMap() map[string]*data.Filter {
	filters := make(map[string]*data.Filter, len(f.items))
	for _, item := range f.items {
		filters[item.Name] = item.Filter
	}
	return filters
}

// GetItems returns the slice of FilterItem objects with names
func (f *Filters) GetItems() []*FilterItem {
	return f.items
}

// GetFilter returns a specific filter by name, or nil if not found
func (f *Filters) GetFilter(name string) *data.Filter {
	for _, item := range f.items {
		if item.Name == name {
			return item.Filter
		}
	}
	return nil
}

// IsEmpty returns true if no filters are defined
func (f *Filters) IsEmpty() bool {
	return len(f.items) == 0
}

// Count returns the number of filters
func (f *Filters) Count() int {
	return len(f.items)
}

// FiltersFromRequest extracts and validates filters from HTTP request
// Parses query parameters:
//   - filters[] - unnamed filters (each directive is a separate filter)
//   - filters[name][] - named filter with unnamed criteria
//   - filters[name][index] - named filter with named criteria
//
// Returns Filters with valid values (empty on error) and any validation errors
func FiltersFromRequest(r *http.Request) (*Filters, error) {
	return FiltersFromRequestWithDefaults(r, nil, nil)
}

// FiltersFromRequestWithDefaults extracts filters with default fallback and optional validation
// If no filter parameters provided, uses defaultFilters
// defaultFilters can be nil for no default filters
// validator can be nil to skip field validation
// Supports unnamed filters, named filters, and mixed:
//   - Unnamed filters: ?filters[]=directive (auto-indexed as "000000000", "000000001", etc.)
//   - Named filters with unnamed criteria: ?filters[cars][]=directive
//   - Named filters with named criteria: ?filters[cars][0]=directive
func FiltersFromRequestWithDefaults(r *http.Request, defaultFilters map[string]*data.Filter, validator validation.FieldValidator) (*Filters, error) {
	query := r.URL.Query()

	// Structure: filterName -> criterionIndex -> directive
	filterMap := make(map[string]map[string]string)
	unnamedFilterIndex := 0

	// First pass: Handle unnamed filters (filters[])
	unnamedFilters := query["filters[]"]
	for _, directive := range unnamedFilters {
		// Each unnamed filter gets its own auto-generated name
		filterName := fmt.Sprintf("%09d", unnamedFilterIndex)
		if filterMap[filterName] == nil {
			filterMap[filterName] = make(map[string]string)
		}
		// Each unnamed filter has a single criterion at index "000000000"
		filterMap[filterName]["000000000"] = directive
		unnamedFilterIndex++
	}

	// Second pass: Handle named filters (filters[name][] or filters[name][index])
	for key, values := range query {
		if key == "filters[]" {
			continue // Already handled above
		}

		// Match pattern: filters[filterName][criterionIndex]
		if strings.HasPrefix(key, "filters[") && strings.Contains(key, "][") {
			// Extract filter name and criterion index
			// Example: "filters[cars][0]" -> filterName="cars", index="0"
			// Example: "filters[cars][]" -> filterName="cars", index="" (unnamed)

			parts := strings.SplitN(key[8:], "][", 2) // Skip "filters["
			if len(parts) != 2 {
				continue
			}

			filterName := parts[0]
			indexPart := strings.TrimSuffix(parts[1], "]")

			if filterMap[filterName] == nil {
				filterMap[filterName] = make(map[string]string)
			}

			// Handle unnamed criterion: filters[cars][]
			if indexPart == "" {
				// Auto-generate numeric index with zero-padding for each value
				unnamedCriterionIndex := 0
				for _, directive := range values {
					for {
						index := fmt.Sprintf("%09d", unnamedCriterionIndex)
						if _, exists := filterMap[filterName][index]; !exists {
							filterMap[filterName][index] = directive
							break
						}
						unnamedCriterionIndex++
					}
					unnamedCriterionIndex++
				}
			} else {
				// Named criterion: filters[cars][0]
				filterMap[filterName][indexPart] = values[0]
			}
		}
	}

	// If no filter parameters found, use defaults
	if len(filterMap) == 0 {
		if defaultFilters != nil {
			return filtersFromMap(defaultFilters), nil
		}
		return &Filters{items: make([]*FilterItem, 0)}, nil
	}

	// Process each filter
	items := make([]*FilterItem, 0, len(filterMap))
	var errors []string

	// Sort filter names alphabetically for consistent ordering
	filterNames := make([]string, 0, len(filterMap))
	for name := range filterMap {
		filterNames = append(filterNames, name)
	}
	sort.Strings(filterNames)

	for _, filterName := range filterNames {
		criteriaMap := filterMap[filterName]

		// Sort criterion indices alphabetically
		indices := make([]string, 0, len(criteriaMap))
		for index := range criteriaMap {
			indices = append(indices, index)
		}
		sort.Strings(indices)

		// Parse criteria for this filter
		criteria := make([]data.Criterion, 0, len(indices))
		for criterionIndex, index := range indices {
			directive := criteriaMap[index]

			criterion, err := DirectiveToDataCriterion(directive)
			if err != nil {
				errors = append(errors, fmt.Sprintf("filters[%s][%s] (%q): %s", filterName, index, directive, err.Error()))
				continue
			}

			// Validate field if validator is provided
			if validator != nil {
				if err := validator.ValidateFilterField(criterion.GetKey(), filterName, criterionIndex); err != nil {
					errors = append(errors, err.Error())
					continue // Skip invalid field
				}
			}

			criteria = append(criteria, criterion)
		}

		// Only create filter if we have valid criteria
		if len(criteria) > 0 {
			filter := data.NewFilter()
			filter.Criteria = criteria

			items = append(items, &FilterItem{
				Name:   filterName,
				Filter: filter,
			})
		}
	}

	// If all criteria were invalid and we have defaults, use defaults
	if len(items) == 0 && len(errors) > 0 && defaultFilters != nil {
		return filtersFromMap(defaultFilters), joinErrors(errors)
	}

	// Return filters with any errors
	filters := &Filters{items: items}
	return filters, joinErrors(errors)
}

// filtersFromMap converts a map of filters to Filters with names preserved
func filtersFromMap(filterMap map[string]*data.Filter) *Filters {
	if filterMap == nil {
		return &Filters{items: make([]*FilterItem, 0)}
	}

	// Sort filter names alphabetically for consistent ordering
	names := make([]string, 0, len(filterMap))
	for name := range filterMap {
		names = append(names, name)
	}
	sort.Strings(names)

	items := make([]*FilterItem, 0, len(filterMap))
	for _, name := range names {
		items = append(items, &FilterItem{
			Name:   name,
			Filter: filterMap[name],
		})
	}
	return &Filters{items: items}
}

// joinErrors combines multiple error messages into a single error
func joinErrors(errors []string) error {
	if len(errors) == 0 {
		return nil
	}
	return fmt.Errorf("invalid filter parameters: %s", strings.Join(errors, "; "))
}

// FiltersFromGinContext is a convenience function for Gin framework
func FiltersFromGinContext(c *gin.Context) (*Filters, error) {
	return FiltersFromRequest(c.Request)
}

// FiltersFromGinContextWithDefaults is a convenience function for Gin framework with defaults and optional validation
func FiltersFromGinContextWithDefaults(c *gin.Context, defaultFilters map[string]*data.Filter, validator validation.FieldValidator) (*Filters, error) {
	return FiltersFromRequestWithDefaults(c.Request, defaultFilters, validator)
}

// DirectiveToDataCriterion converts a criterion directive string to a data.Criterion
// Format: {logic}-{key}-{operator}-{type}-{value} or {logic}:{key}:{operator}:{type}:{value}
// Example: "and-make-eq-value-BMW" -> Criterion{Logic: "AND", Key: "make", Operator: "eq", Type: "value", Value: "BMW"}
// Example: "and:make:eq:value:BMW" -> Criterion{Logic: "AND", Key: "make", Operator: "eq", Type: "value", Value: "BMW"}
//
// Parts:
//   - logic: "and" or "or" (case insensitive, converted to uppercase)
//   - key: Field name (case insensitive, converted to lowercase)
//   - operator: One of the valid criterion operators (case insensitive, converted to lowercase)
//   - type: "value" or "field" (case insensitive, converted to lowercase)
//   - value: The value to compare (case sensitive, can contain separators)
func DirectiveToDataCriterion(directive string) (data.Criterion, error) {
	if directive == "" {
		return nil, fmt.Errorf("directive cannot be empty")
	}

	// Determine which separator is used (prefer colon if both are present)
	separator := "-"
	if strings.Contains(directive, ":") {
		separator = ":"
	}

	// Split on separator, minimum 5 parts: logic-key-operator-type-value
	parts := strings.SplitN(directive, separator, 5)
	if len(parts) < 5 {
		return nil, fmt.Errorf("invalid directive format (expected: logic%skey%soperator%stype%svalue)", separator, separator, separator, separator)
	}

	logic := strings.ToUpper(parts[0])
	key := strings.ToLower(parts[1])
	operator := strings.ToLower(parts[2])
	criterionType := strings.ToLower(parts[3])
	value := parts[4] // Case sensitive

	// Validate logic
	if !data.IsValidCriterionLogic(logic) {
		validLogic := strings.Join(data.GetAvailableCriterionLogic(), ", ")
		return nil, fmt.Errorf("part 1 (logic) must be one of (%s), got %q", validLogic, parts[0])
	}

	// Validate key
	if key == "" {
		return nil, fmt.Errorf("part 2 (key) cannot be empty")
	}

	// Validate operator
	if !data.IsValidCriterionOperator(operator) {
		validOps := strings.Join(data.GetAvailableCriterionOperators(), ", ")
		return nil, fmt.Errorf("part 3 (operator) must be one of (%s), got %q", validOps, parts[2])
	}

	// Validate type
	if !data.IsValidCriterionType(criterionType) {
		validTypes := strings.Join(data.GetAvailableCriterionTypes(), ", ")
		return nil, fmt.Errorf("part 4 (type) must be one of (%s), got %q", validTypes, parts[3])
	}

	// Use existing data.NewStringCriterionFull
	return data.NewStringCriterionFull(logic, key, operator, criterionType, value)
}
