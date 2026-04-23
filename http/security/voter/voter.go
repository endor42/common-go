package voter

// VoterInterface defines the interface for authorization voters.
// Voters are responsible for making authorization decisions based on an AuthorizationContext.
type VoterInterface interface {
	// HasPermission checks if the subject has the requested permission.
	// ctx carries the full authorization context including subject, resource, action, and organisation.
	// Returns true if the voter grants permission, false otherwise.
	HasPermission(ctx AuthorizationContext) bool
}

