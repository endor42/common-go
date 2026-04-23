package voter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestNewRoleVoter(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	assert.NotNil(t, voter)
	assert.Equal(t, "ROLE_ADMIN", voter.AdminRole)
	assert.Equal(t, logger, voter.Logger)
}

func TestNewRoleVoterWithAdminRole(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoterWithAdminRole("ROLE_SUPERADMIN", logger)

	assert.NotNil(t, voter)
	assert.Equal(t, "ROLE_SUPERADMIN", voter.AdminRole)
	assert.Equal(t, logger, voter.Logger)
}

// TestRoleVoter_HasPermission_AlwaysFalse verifies that RoleVoter is dormant in Phase 4.
// RoleVoter will be reactivated in Phase 5 when JWT tokens carry role claims.
func TestRoleVoter_HasPermission_AlwaysFalse(t *testing.T) {
	logger := zap.NewNop()
	rv := NewRoleVoter(logger)

	// RoleVoter is dormant in Phase 4 — always returns false regardless of context
	assert.False(t, rv.HasPermission(AuthorizationContext{
		Subject:  "user-1",
		Resource: "iam:users",
		Action:   "read",
	}))
	assert.False(t, rv.HasPermission(AuthorizationContext{
		Subject:  "admin",
		Resource: "iam:roles",
		Action:   "delete",
	}))
	assert.False(t, rv.HasPermission(AuthorizationContext{
		Subject:      "superadmin",
		Resource:     "iam:permissions",
		Action:       "create",
		Organisation: "org-1",
		Attributes:   map[string]any{},
	}))
}

// TestRoleVoter_HasPermission_AuthorizationContextFields verifies AuthorizationContext fields
// are accessible without error — important for the ABAC extension hook.
func TestRoleVoter_HasPermission_AuthorizationContextFields(t *testing.T) {
	ctx := AuthorizationContext{
		Subject:      "uid-123",
		Resource:     "iam:users",
		Action:       "read",
		Organisation: "org-456",
		Attributes:   map[string]any{},
	}

	assert.Equal(t, "uid-123", ctx.Subject)
	assert.Equal(t, "iam:users", ctx.Resource)
	assert.Equal(t, "read", ctx.Action)
	assert.Equal(t, "org-456", ctx.Organisation)
	assert.NotNil(t, ctx.Attributes)
}
