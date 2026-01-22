package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewValidator_SimpleMode(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	assert.NotNil(t, validator)
	assert.True(t, validator.IsValid("id"))
	assert.True(t, validator.IsValid("name"))
	assert.True(t, validator.IsValid("email"))
	assert.False(t, validator.IsValid("password"))

	// All fields should be sortable, filterable, and displayable in simple mode
	assert.True(t, validator.IsValidForSort("id"))
	assert.True(t, validator.IsValidForFilter("name"))
	assert.True(t, validator.IsValidForDisplay("email"))
}

func TestNewValidator_CaseInsensitive(t *testing.T) {
	validator := NewValidator([]string{"id", "Name", "EMAIL"}, false)

	assert.True(t, validator.IsValid("id"))
	assert.True(t, validator.IsValid("ID"))
	assert.True(t, validator.IsValid("name"))
	assert.True(t, validator.IsValid("NAME"))
	assert.True(t, validator.IsValid("Name"))
	assert.True(t, validator.IsValid("email"))
	assert.True(t, validator.IsValid("EMAIL"))
	assert.True(t, validator.IsValid("Email"))
}

func TestNewValidator_CaseSensitive(t *testing.T) {
	validator := NewValidator([]string{"id", "Name", "EMAIL"}, true)

	assert.True(t, validator.IsValid("id"))
	assert.False(t, validator.IsValid("ID"))
	assert.True(t, validator.IsValid("Name"))
	assert.False(t, validator.IsValid("name"))
	assert.True(t, validator.IsValid("EMAIL"))
	assert.False(t, validator.IsValid("email"))
}

func TestNewValidatorWithConfig_AdvancedMode(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{
			Name:        "id",
			Sortable:    true,
			Filterable:  true,
			Displayable: true,
		},
		{
			Name:        "name",
			Aliases:     []string{"full_name", "username"},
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
			Displayable: false, // Never expose password
		},
	}, true)

	// Test primary names
	assert.True(t, validator.IsValid("id"))
	assert.True(t, validator.IsValid("name"))
	assert.True(t, validator.IsValid("email"))
	assert.True(t, validator.IsValid("password_hash"))

	// Test aliases
	assert.True(t, validator.IsValid("full_name"))
	assert.True(t, validator.IsValid("username"))

	// Test sortable
	assert.True(t, validator.IsValidForSort("id"))
	assert.True(t, validator.IsValidForSort("name"))
	assert.True(t, validator.IsValidForSort("full_name")) // Alias should work
	assert.False(t, validator.IsValidForSort("email"))
	assert.False(t, validator.IsValidForSort("password_hash"))

	// Test filterable
	assert.True(t, validator.IsValidForFilter("id"))
	assert.True(t, validator.IsValidForFilter("name"))
	assert.True(t, validator.IsValidForFilter("email"))
	assert.False(t, validator.IsValidForFilter("password_hash"))

	// Test displayable
	assert.True(t, validator.IsValidForDisplay("id"))
	assert.True(t, validator.IsValidForDisplay("name"))
	assert.True(t, validator.IsValidForDisplay("email"))
	assert.False(t, validator.IsValidForDisplay("password_hash"))
}

func TestGetFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id"},
		{Name: "name", Aliases: []string{"full_name"}},
		{Name: "email"},
	}, true)

	fields := validator.GetFields()
	assert.Equal(t, []string{"email", "id", "name"}, fields) // Should be sorted
}

func TestGetSortableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Sortable: true},
		{Name: "name", Sortable: true},
		{Name: "email", Sortable: false},
		{Name: "password", Sortable: false},
	}, true)

	fields := validator.GetSortableFields()
	assert.Equal(t, []string{"id", "name"}, fields)
}

func TestGetFilterableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Filterable: true},
		{Name: "name", Filterable: true},
		{Name: "email", Filterable: true},
		{Name: "password", Filterable: false},
	}, true)

	fields := validator.GetFilterableFields()
	assert.Equal(t, []string{"email", "id", "name"}, fields)
}

func TestGetDisplayableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Displayable: true},
		{Name: "name", Displayable: true},
		{Name: "email", Displayable: true},
		{Name: "password", Displayable: false},
	}, true)

	fields := validator.GetDisplayableFields()
	assert.Equal(t, []string{"email", "id", "name"}, fields)
}

func TestValidateSortField_Valid(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateSortField("id", 0)
	assert.NoError(t, err)

	err = validator.ValidateSortField("name", 1)
	assert.NoError(t, err)
}

func TestValidateSortField_InvalidField(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateSortField("password", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sort[0] failed validation")
	assert.Contains(t, err.Error(), "part 1 (field) must be one of")
	assert.Contains(t, err.Error(), "email, id, name")
	assert.Contains(t, err.Error(), `"password" given instead`)
}

func TestValidateSortField_FieldExistsButNotSortable(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Sortable: true},
		{Name: "name", Sortable: true},
		{Name: "email", Sortable: false},
	}, true)

	err := validator.ValidateSortField("email", 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sort[1] failed validation")
	assert.Contains(t, err.Error(), `field "email" exists but is not sortable`)
	assert.Contains(t, err.Error(), "Sortable fields are: id, name")
}

func TestValidateSortField_NoSortableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Sortable: false},
		{Name: "name", Sortable: false},
	}, true)

	err := validator.ValidateSortField("id", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "sort[0] failed validation")
	assert.Contains(t, err.Error(), `field "id" exists but is not sortable`)
	assert.Contains(t, err.Error(), "no fields are available for sorting")
}

func TestValidateFilterField_Valid(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateFilterField("id", "cars", 0)
	assert.NoError(t, err)

	err = validator.ValidateFilterField("name", "000000000", 1)
	assert.NoError(t, err)
}

func TestValidateFilterField_InvalidField(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateFilterField("password", "cars", 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `filter "cars" failed validation`)
	assert.Contains(t, err.Error(), "criterion with index 1 failed validation")
	assert.Contains(t, err.Error(), "part 2 (field) must be one of")
	assert.Contains(t, err.Error(), "email, id, name")
	assert.Contains(t, err.Error(), `"password" given instead`)
}

func TestValidateFilterField_FieldExistsButNotFilterable(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Filterable: true},
		{Name: "name", Filterable: true},
		{Name: "password_hash", Filterable: false},
	}, true)

	err := validator.ValidateFilterField("password_hash", "users", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `filter "users" failed validation`)
	assert.Contains(t, err.Error(), "criterion with index 0 failed validation")
	assert.Contains(t, err.Error(), `field "password_hash" exists but is not filterable`)
	assert.Contains(t, err.Error(), "Filterable fields are: id, name")
}

func TestValidateFilterField_NoFilterableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Filterable: false},
		{Name: "name", Filterable: false},
	}, true)

	err := validator.ValidateFilterField("unknown", "cars", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), `filter "cars" failed validation`)
	assert.Contains(t, err.Error(), "criterion with index 0 failed validation")
	assert.Contains(t, err.Error(), "no fields are available for filtering")
}

func TestValidateDisplayField_Valid(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateDisplayField("id", 0)
	assert.NoError(t, err)

	err = validator.ValidateDisplayField("name", 1)
	assert.NoError(t, err)
}

func TestValidateDisplayField_InvalidField(t *testing.T) {
	validator := NewValidator([]string{"id", "name", "email"}, true)

	err := validator.ValidateDisplayField("password", 2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "display[2] failed validation")
	assert.Contains(t, err.Error(), "part 1 (field) must be one of")
	assert.Contains(t, err.Error(), "email, id, name")
	assert.Contains(t, err.Error(), `"password" given instead`)
}

func TestValidateDisplayField_FieldExistsButNotDisplayable(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Displayable: true},
		{Name: "name", Displayable: true},
		{Name: "password_hash", Displayable: false},
	}, true)

	err := validator.ValidateDisplayField("password_hash", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "display[0] failed validation")
	assert.Contains(t, err.Error(), `field "password_hash" exists but is not displayable`)
	assert.Contains(t, err.Error(), "Displayable fields are: id, name")
}

func TestValidateDisplayField_NoDisplayableFields(t *testing.T) {
	validator := NewValidatorWithConfig([]*FieldConfig{
		{Name: "id", Displayable: false},
		{Name: "name", Displayable: false},
	}, true)

	err := validator.ValidateDisplayField("id", 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "display[0] failed validation")
	assert.Contains(t, err.Error(), `field "id" exists but is not displayable`)
	assert.Contains(t, err.Error(), "no fields are available for display")
}
