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
// If called with one argument, creates a Display with no alias
// If called with two arguments, creates a Display with field and alias
func NewDisplay(args ...string) *Display {
	d := &Display{}
	if len(args) > 0 {
		d.Field = args[0]
	}
	if len(args) > 1 {
		d.Alias = args[1]
	}
	return d
}
