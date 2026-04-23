package voter

import "go.uber.org/zap"

// RoleVoter is a voter that checks permissions based on JWT role claims.
// RoleVoter is dormant in Phase 4 — reactivated in Phase 5 when JWT tokens carry role claims.
type RoleVoter struct {
	AdminRole string // Role that has all permissions (default: "ROLE_ADMIN")
	Logger    *zap.Logger
}

// NewRoleVoter creates a new RoleVoter with default admin role
func NewRoleVoter(logger *zap.Logger) *RoleVoter {
	return &RoleVoter{
		AdminRole: "ROLE_ADMIN",
		Logger:    logger,
	}
}

// NewRoleVoterWithAdminRole creates a new RoleVoter with custom admin role
func NewRoleVoterWithAdminRole(adminRole string, logger *zap.Logger) *RoleVoter {
	return &RoleVoter{
		AdminRole: adminRole,
		Logger:    logger,
	}
}

// HasPermission always returns false in Phase 4.
// RoleVoter is dormant in Phase 4 — reactivated in Phase 5 when JWT tokens carry role claims.
func (rv *RoleVoter) HasPermission(ctx AuthorizationContext) bool {
	rv.Logger.Sugar().Debugw("RoleVoter: dormant in Phase 4 — returning false",
		zap.String("subject", ctx.Subject),
		zap.String("resource", ctx.Resource),
		zap.String("action", ctx.Action))
	return false
}

