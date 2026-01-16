package data

// Display represents a field to be displayed with an alias.
// This allows the API to return a different name for a field than the one used in the database.
// For example, the database field "date_of_birth" can be displayed as "dob".
type Display struct {
	Field string
	Alias string
}

// NewDisplay creates a new Display
// Example: NewDisplay("date_of_birth", "dob")
func NewDisplay(field, alias string) *Display {
	return &Display{
		Field: field,
		Alias: alias,
	}
}
