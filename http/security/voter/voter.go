package voter

import "github.com/endor42/common-go/http/security/user"

// VoterInterface defines the interface for authorization voters
// Voters are responsible for making authorization decisions based on subject, permission, and user token
type VoterInterface interface {
	// HasPermission checks if the user has the specified permission on the subject
	// subject: the resource being accessed (e.g., "permission", "document", "user")
	// permission: the action being performed (e.g., "read", "create", "update", "delete")
	// token: the authentication token containing the user information
	// Returns true if the user has permission, false otherwise
	HasPermission(subject string, permission string, token user.TokenInterface) bool
}

