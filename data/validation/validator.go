package validation

import (
	"fmt"
	"sort"
	"strings"
)

// FieldValidator defines the interface for field validation
type FieldValidator interface {
	// GetFields returns all allowed field names (including aliases)
	GetFields() []string

	// GetSortableFields returns fields that can be used for sorting
	GetSortableFields() []string

	// GetFilterableFields returns fields that can be used for filtering
	GetFilterableFields() []string

	// GetDisplayableFields returns fields that can be used for display
	GetDisplayableFields() []string

	// IsValid checks if a field is valid (for any operation)
	IsValid(field string) bool

	// IsValidForSort checks if field can be used for sorting
	IsValidForSort(field string) bool

	// IsValidForFilter checks if field can be used for filtering
	IsValidForFilter(field string) bool

	// IsValidForDisplay checks if field can be used for display
	IsValidForDisplay(field string) bool

	// ValidateSortField validates a single sort field with detailed error message
	ValidateSortField(field string, sortIndex int) error

	// ValidateFilterField validates a single filter field with detailed error message
	ValidateFilterField(field string, filterName string, criterionIndex int) error

	// ValidateDisplayField validates a single display field with detailed error message
	ValidateDisplayField(field string, displayIndex int) error
}

// FieldConfig defines configuration for a single field
type FieldConfig struct {
	Name        string   // Primary field name
	Aliases     []string // Alternative names (optional)
	Sortable    bool     // Can be used in sorts (default: true)
	Filterable  bool     // Can be used in filters (default: true)
	Displayable bool     // Can be used in displays (default: true)
}

// Validator implements FieldValidator with support for simple and advanced modes
type Validator struct {
	fields        map[string]*fieldInfo // Map of normalized field name to field info
	caseSensitive bool                  // Whether field matching is case-sensitive
}

// fieldInfo stores internal field information
type fieldInfo struct {
	primaryName string   // Primary field name (for display in error messages)
	aliases     []string // All names (primary + aliases)
	sortable    bool
	filterable  bool
	displayable bool
}

// NewValidator creates a new Validator from field names (simple mode)
// All fields are sortable, filterable, and displayable by default
func NewValidator(fields []string, caseSensitive bool) *Validator {
	configs := make([]*FieldConfig, len(fields))
	for i, field := range fields {
		configs[i] = &FieldConfig{
			Name:        field,
			Sortable:    true,
			Filterable:  true,
			Displayable: true,
		}
	}
	return NewValidatorWithConfig(configs, caseSensitive)
}

// NewValidatorWithConfig creates a new Validator with field configurations (advanced mode)
func NewValidatorWithConfig(configs []*FieldConfig, caseSensitive bool) *Validator {
	v := &Validator{
		fields:        make(map[string]*fieldInfo),
		caseSensitive: caseSensitive,
	}

	for _, config := range configs {
		// Create field info
		info := &fieldInfo{
			primaryName: config.Name,
			aliases:     append([]string{config.Name}, config.Aliases...),
			sortable:    config.Sortable,
			filterable:  config.Filterable,
			displayable: config.Displayable,
		}

		// Add primary name and all aliases to the map
		for _, name := range info.aliases {
			key := v.normalizeField(name)
			v.fields[key] = info
		}
	}

	return v
}

// normalizeField normalizes a field name for comparison
func (v *Validator) normalizeField(field string) string {
	if v.caseSensitive {
		return field
	}
	return strings.ToLower(field)
}

// getFieldInfo returns field info for a given field name
func (v *Validator) getFieldInfo(field string) *fieldInfo {
	return v.fields[v.normalizeField(field)]
}

// GetFields returns all allowed field names (primary names only)
func (v *Validator) GetFields() []string {
	seen := make(map[string]bool)
	fields := []string{}

	for _, info := range v.fields {
		if !seen[info.primaryName] {
			fields = append(fields, info.primaryName)
			seen[info.primaryName] = true
		}
	}

	sort.Strings(fields)
	return fields
}

// GetSortableFields returns fields that can be used for sorting
func (v *Validator) GetSortableFields() []string {
	return v.getFieldsByCapability(func(info *fieldInfo) bool { return info.sortable })
}

// GetFilterableFields returns fields that can be used for filtering
func (v *Validator) GetFilterableFields() []string {
	return v.getFieldsByCapability(func(info *fieldInfo) bool { return info.filterable })
}

// GetDisplayableFields returns fields that can be used for display
func (v *Validator) GetDisplayableFields() []string {
	return v.getFieldsByCapability(func(info *fieldInfo) bool { return info.displayable })
}

// getFieldsByCapability returns fields matching a capability predicate
func (v *Validator) getFieldsByCapability(predicate func(*fieldInfo) bool) []string {
	seen := make(map[string]bool)
	fields := []string{}

	for _, info := range v.fields {
		if !seen[info.primaryName] && predicate(info) {
			fields = append(fields, info.primaryName)
			seen[info.primaryName] = true
		}
	}

	sort.Strings(fields)
	return fields
}

// IsValid checks if a field is valid (for any operation)
func (v *Validator) IsValid(field string) bool {
	return v.getFieldInfo(field) != nil
}

// IsValidForSort checks if field can be used for sorting
func (v *Validator) IsValidForSort(field string) bool {
	info := v.getFieldInfo(field)
	return info != nil && info.sortable
}

// IsValidForFilter checks if field can be used for filtering
func (v *Validator) IsValidForFilter(field string) bool {
	info := v.getFieldInfo(field)
	return info != nil && info.filterable
}

// IsValidForDisplay checks if field can be used for display
func (v *Validator) IsValidForDisplay(field string) bool {
	info := v.getFieldInfo(field)
	return info != nil && info.displayable
}

// ValidateSortField validates a single sort field with detailed error message
// sortIndex: the index of the sort parameter (e.g., 0 for first sort, 1 for second)
// Returns nil if valid, detailed error message if invalid
func (v *Validator) ValidateSortField(field string, sortIndex int) error {
	info := v.getFieldInfo(field)

	// Field doesn't exist at all
	if info == nil {
		sortableFields := v.GetSortableFields()
		if len(sortableFields) == 0 {
			return fmt.Errorf("sort[%d] failed validation: no fields are available for sorting", sortIndex)
		}
		return fmt.Errorf("sort[%d] failed validation: part 1 (field) must be one of %s, %q given instead",
			sortIndex, strings.Join(sortableFields, ", "), field)
	}

	// Field exists but not sortable
	if !info.sortable {
		sortableFields := v.GetSortableFields()
		if len(sortableFields) == 0 {
			return fmt.Errorf("sort[%d] failed validation: field %q exists but is not sortable, and no fields are available for sorting",
				sortIndex, field)
		}
		return fmt.Errorf("sort[%d] failed validation: field %q exists but is not sortable. Sortable fields are: %s",
			sortIndex, field, strings.Join(sortableFields, ", "))
	}

	return nil
}

// ValidateFilterField validates a single filter field with detailed error message
// filterName: the name of the filter (e.g., "cars", "000000000" for unnamed)
// criterionIndex: the index of the criterion within the filter
// Returns nil if valid, detailed error message if invalid
func (v *Validator) ValidateFilterField(field string, filterName string, criterionIndex int) error {
	info := v.getFieldInfo(field)

	// Field doesn't exist at all
	if info == nil {
		filterableFields := v.GetFilterableFields()
		if len(filterableFields) == 0 {
			return fmt.Errorf("filter %q failed validation: criterion with index %d failed validation: no fields are available for filtering",
				filterName, criterionIndex)
		}
		return fmt.Errorf("filter %q failed validation: criterion with index %d failed validation: part 2 (field) must be one of %s, %q given instead",
			filterName, criterionIndex, strings.Join(filterableFields, ", "), field)
	}

	// Field exists but not filterable
	if !info.filterable {
		filterableFields := v.GetFilterableFields()
		if len(filterableFields) == 0 {
			return fmt.Errorf("filter %q failed validation: criterion with index %d failed validation: field %q exists but is not filterable, and no fields are available for filtering",
				filterName, criterionIndex, field)
		}
		return fmt.Errorf("filter %q failed validation: criterion with index %d failed validation: field %q exists but is not filterable. Filterable fields are: %s",
			filterName, criterionIndex, field, strings.Join(filterableFields, ", "))
	}

	return nil
}

// ValidateDisplayField validates a single display field with detailed error message
// displayIndex: the index of the display parameter (e.g., 0 for first display, 1 for second)
// Returns nil if valid, detailed error message if invalid
func (v *Validator) ValidateDisplayField(field string, displayIndex int) error {
	info := v.getFieldInfo(field)

	// Field doesn't exist at all
	if info == nil {
		displayableFields := v.GetDisplayableFields()
		if len(displayableFields) == 0 {
			return fmt.Errorf("display[%d] failed validation: no fields are available for display", displayIndex)
		}
		return fmt.Errorf("display[%d] failed validation: part 1 (field) must be one of %s, %q given instead",
			displayIndex, strings.Join(displayableFields, ", "), field)
	}

	// Field exists but not displayable
	if !info.displayable {
		displayableFields := v.GetDisplayableFields()
		if len(displayableFields) == 0 {
			return fmt.Errorf("display[%d] failed validation: field %q exists but is not displayable, and no fields are available for display",
				displayIndex, field)
		}
		return fmt.Errorf("display[%d] failed validation: field %q exists but is not displayable. Displayable fields are: %s",
			displayIndex, field, strings.Join(displayableFields, ", "))
	}

	return nil
}
