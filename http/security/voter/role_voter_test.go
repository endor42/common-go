package voter

import (
	"testing"

	"github.com/endor42/common-go/http/security/user"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// MockToken is a mock implementation of TokenInterface for testing
type MockToken struct {
	User         user.UserInterface
	Organisation string
}

func (m *MockToken) GetUser() user.UserInterface {
	return m.User
}

func (m *MockToken) GetCredentials() string {
	return "mock-credentials"
}

func (m *MockToken) GetOrganisation() string {
	return m.Organisation
}

// MockUser is a mock implementation of UserInterface for testing
type MockUser struct {
	Identifier string
	Roles      []string
}

func (m *MockUser) GetUserIdentifier() string {
	return m.Identifier
}

func (m *MockUser) GetRoles() []string {
	return m.Roles
}

func (m *MockUser) GetEncodedCredentials() string {
	return "encoded"
}

func (m *MockUser) IsEnabled() bool {
	return true
}

func (m *MockUser) IsAccountNonExpired() bool {
	return true
}

func (m *MockUser) IsAccountNonLocked() bool {
	return true
}

func (m *MockUser) IsCredentialsNonExpired() bool {
	return true
}

func (m *MockUser) EraseCredentials() {
	// No-op for mock
}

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

func TestRoleVoter_HasPermission_NilToken(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	result := voter.HasPermission("document", "read", nil)
	assert.False(t, result)
}

func TestRoleVoter_HasPermission_AdminRole(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	mockUser := &MockUser{
		Identifier: "admin",
		Roles:      []string{"ROLE_ADMIN"},
	}
	mockToken := &MockToken{User: mockUser}

	// Admin should have all permissions
	assert.True(t, voter.HasPermission("document", "read", mockToken))
	assert.True(t, voter.HasPermission("document", "create", mockToken))
	assert.True(t, voter.HasPermission("user", "delete", mockToken))
	assert.True(t, voter.HasPermission("permission", "update", mockToken))
}

func TestRoleVoter_HasPermission_SpecificRole(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	mockUser := &MockUser{
		Identifier: "user1",
		Roles:      []string{"ROLE_DOCUMENT_READ", "ROLE_USER_CREATE"},
	}
	mockToken := &MockToken{User: mockUser}

	// Should have document read permission
	assert.True(t, voter.HasPermission("document", "read", mockToken))

	// Should have user create permission
	assert.True(t, voter.HasPermission("user", "create", mockToken))

	// Should NOT have document create permission
	assert.False(t, voter.HasPermission("document", "create", mockToken))

	// Should NOT have user delete permission
	assert.False(t, voter.HasPermission("user", "delete", mockToken))
}

func TestRoleVoter_HasPermission_CaseInsensitive(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	mockUser := &MockUser{
		Identifier: "user1",
		Roles:      []string{"ROLE_DOCUMENT_READ"},
	}
	mockToken := &MockToken{User: mockUser}

	// Should work with lowercase subject and permission
	assert.True(t, voter.HasPermission("document", "read", mockToken))

	// Should work with mixed case
	assert.True(t, voter.HasPermission("Document", "Read", mockToken))

	// Should work with uppercase
	assert.True(t, voter.HasPermission("DOCUMENT", "READ", mockToken))
}

func TestRoleVoter_HasPermission_NoMatchingRole(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	mockUser := &MockUser{
		Identifier: "user1",
		Roles:      []string{"ROLE_USER"},
	}
	mockToken := &MockToken{User: mockUser}

	// Should not have any specific permissions
	assert.False(t, voter.HasPermission("document", "read", mockToken))
	assert.False(t, voter.HasPermission("user", "create", mockToken))
}

func TestRoleVoter_HasPermission_CustomAdminRole(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoterWithAdminRole("ROLE_SUPERADMIN", logger)

	mockUser := &MockUser{
		Identifier: "superadmin",
		Roles:      []string{"ROLE_SUPERADMIN"},
	}
	mockToken := &MockToken{User: mockUser}

	// Custom admin role should have all permissions
	assert.True(t, voter.HasPermission("document", "read", mockToken))
	assert.True(t, voter.HasPermission("user", "delete", mockToken))
}

func TestRoleVoter_HasPermission_MultipleRoles(t *testing.T) {
	logger := zap.NewNop()
	voter := NewRoleVoter(logger)

	mockUser := &MockUser{
		Identifier: "user1",
		Roles: []string{
			"ROLE_USER",
			"ROLE_DOCUMENT_READ",
			"ROLE_DOCUMENT_CREATE",
			"ROLE_PERMISSION_READ",
		},
	}
	mockToken := &MockToken{User: mockUser}

	// Should have document read and create
	assert.True(t, voter.HasPermission("document", "read", mockToken))
	assert.True(t, voter.HasPermission("document", "create", mockToken))

	// Should have permission read
	assert.True(t, voter.HasPermission("permission", "read", mockToken))

	// Should NOT have document delete
	assert.False(t, voter.HasPermission("document", "delete", mockToken))

	// Should NOT have permission create
	assert.False(t, voter.HasPermission("permission", "create", mockToken))
}
