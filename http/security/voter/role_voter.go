package voter

import (
	"fmt"
	"strings"

	"github.com/endor42/common-go/http/security/user"
	"go.uber.org/zap"
)

// RoleVoter is a voter that checks permissions based on user roles
// It uses a naming convention: ROLE_<SUBJECT>_<PERMISSION>
// For example: ROLE_DOCUMENT_READ, ROLE_USER_CREATE, ROLE_PERMISSION_DELETE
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

// HasPermission checks if the user has the specified permission on the subject
// It checks for:
// 1. Admin role (grants all permissions)
// 2. Specific role in format: ROLE_<SUBJECT>_<PERMISSION>
func (rv *RoleVoter) HasPermission(subject string, permission string, token user.TokenInterface) bool {
	if token == nil || token.GetUser() == nil {
		rv.Logger.Sugar().Debugw("RoleVoter: No token or user provided")
		return false
	}

	u := token.GetUser()
	roles := u.GetRoles()

	// Check if user has admin role (grants all permissions)
	for _, role := range roles {
		if role == rv.AdminRole {
			rv.Logger.Sugar().Debugw("RoleVoter: Admin role grants permission",
				zap.String("user", u.GetUserIdentifier()),
				zap.String("admin_role", rv.AdminRole),
				zap.String("subject", subject),
				zap.String("permission", permission))
			return true
		}
	}

	// Build the required role: ROLE_<SUBJECT>_<PERMISSION>
	requiredRole := fmt.Sprintf("ROLE_%s_%s",
		strings.ToUpper(subject),
		strings.ToUpper(permission))

	// Check if user has the specific role
	for _, role := range roles {
		if role == requiredRole {
			rv.Logger.Sugar().Debugw("RoleVoter: Specific role grants permission",
				zap.String("user", u.GetUserIdentifier()),
				zap.String("role", requiredRole),
				zap.String("subject", subject),
				zap.String("permission", permission))
			return true
		}
	}

	rv.Logger.Sugar().Debugw("RoleVoter: Permission denied",
		zap.String("user", u.GetUserIdentifier()),
		zap.String("required_role", requiredRole),
		zap.Strings("user_roles", roles),
		zap.String("subject", subject),
		zap.String("permission", permission))

	return false
}

