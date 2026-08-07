package voter

// AuthorizationContext carries all context needed for an authorization decision.
// Attributes is the ABAC extension hook — populated in future phases.
type AuthorizationContext struct {
	Subject      string         // user public_id from token
	Resource     string         // e.g. "iam:users" (service:resource)
	Action       string         // e.g. "read"
	Organisation string         // org public_id from token (caller's org)
	Owner        string         // org public_id of the resource owner; empty means no ownership check
	Attributes   map[string]any // ABAC hook — empty map in Phase 4
}
