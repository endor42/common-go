package checker

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/user"
	"github.com/endor42/common-go/http/security/voter"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// MockVoter is a mock implementation of VoterInterface for testing
type MockVoter struct {
	ShouldGrant bool
}

func (m *MockVoter) HasPermission(ctx voter.AuthorizationContext) bool {
	return m.ShouldGrant
}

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
}

func (m *MockUser) GetUserIdentifier() string {
	return m.Identifier
}

func (m *MockUser) GetRoles() []string {
	return []string{"ROLE_USER"}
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

func TestNewChecker(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	assert.NotNil(t, checker)
	assert.NotNil(t, checker.Voters)
	assert.Equal(t, 0, len(checker.Voters))
	assert.Equal(t, logger, checker.Logger)
}

func TestAddVoter(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	voter1 := &MockVoter{ShouldGrant: true}
	voter2 := &MockVoter{ShouldGrant: false}

	checker.AddVoter(voter1)
	assert.Equal(t, 1, len(checker.Voters))

	checker.AddVoter(voter2)
	assert.Equal(t, 2, len(checker.Voters))
}

func TestHasPermission_NoVoters_EmptyContext(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// No voters registered → always false regardless of context
	result := checker.HasPermission(voter.AuthorizationContext{Resource: "document", Action: "read"})
	assert.False(t, result)
}

func TestHasPermission_NoVoters(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	result := checker.HasPermission(voter.AuthorizationContext{Subject: "testuser", Resource: "document", Action: "read"})
	assert.False(t, result)
}

func TestHasPermission_VoterGrantsPermission(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	voter1 := &MockVoter{ShouldGrant: true}
	checker.AddVoter(voter1)

	result := checker.HasPermission(voter.AuthorizationContext{Subject: "testuser", Resource: "document", Action: "read"})
	assert.True(t, result)
}

func TestHasPermission_VoterDeniesPermission(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	voter1 := &MockVoter{ShouldGrant: false}
	checker.AddVoter(voter1)

	result := checker.HasPermission(voter.AuthorizationContext{Subject: "testuser", Resource: "document", Action: "read"})
	assert.False(t, result)
}

func TestHasPermission_MultipleVoters_OneGrants(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Add multiple voters, one grants permission
	voter1 := &MockVoter{ShouldGrant: false}
	voter2 := &MockVoter{ShouldGrant: true}
	voter3 := &MockVoter{ShouldGrant: false}

	checker.AddVoter(voter1)
	checker.AddVoter(voter2)
	checker.AddVoter(voter3)

	// Should return true because voter2 grants permission (affirmative strategy)
	result := checker.HasPermission(voter.AuthorizationContext{Subject: "testuser", Resource: "document", Action: "read"})
	assert.True(t, result)
}

func TestHasPermission_MultipleVoters_AllDeny(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Add multiple voters, all deny permission
	voter1 := &MockVoter{ShouldGrant: false}
	voter2 := &MockVoter{ShouldGrant: false}
	voter3 := &MockVoter{ShouldGrant: false}

	checker.AddVoter(voter1)
	checker.AddVoter(voter2)
	checker.AddVoter(voter3)

	// Should return false because all voters deny permission
	result := checker.HasPermission(voter.AuthorizationContext{Subject: "testuser", Resource: "document", Action: "read"})
	assert.False(t, result)
}

func TestToken_WithOrganisation(t *testing.T) {
	mockUser := &MockUser{Identifier: "testuser"}
	mockToken := &MockToken{
		User:         mockUser,
		Organisation: "org-123",
	}

	assert.Equal(t, "org-123", mockToken.GetOrganisation())
	assert.Equal(t, mockUser, mockToken.GetUser())
}

func TestToken_WithoutOrganisation(t *testing.T) {
	mockUser := &MockUser{Identifier: "testuser"}
	mockToken := &MockToken{
		User:         mockUser,
		Organisation: "",
	}

	assert.Equal(t, "", mockToken.GetOrganisation())
}

// ProblemDetail represents RFC 7807 Problem Details for HTTP APIs
type ProblemDetail struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

func TestDenyAccessUnlessGranted_Success(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Add a voter that grants permission
	voter := &MockVoter{ShouldGrant: true}
	checker.AddVoter(voter)

	// Setup Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Set auth_token in context
	mockUser := &MockUser{Identifier: "testuser"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-123"}
	c.Set("auth_token", mockToken)

	// Test DenyAccessUnlessGranted — no resource owner check
	result := checker.DenyAccessUnlessGranted(c, "document", "read", "")

	assert.True(t, result)
	assert.Equal(t, http.StatusOK, w.Code) // No response should be written
}

func TestDenyAccessUnlessGranted_Denied(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Add a voter that denies permission
	voter := &MockVoter{ShouldGrant: false}
	checker.AddVoter(voter)

	// Setup Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Set auth_token in context
	mockUser := &MockUser{Identifier: "testuser"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-123"}
	c.Set("auth_token", mockToken)

	// Test DenyAccessUnlessGranted
	result := checker.DenyAccessUnlessGranted(c, "document", "read", "")

	assert.False(t, result)
	assert.Equal(t, http.StatusForbidden, w.Code)

	var response ProblemDetail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, response.Status)
	assert.Equal(t, "Access denied", response.Title)
	assert.Equal(t, "Insufficient permissions", response.Detail)
	assert.Equal(t, "https://common-go.endor42.com/problems/access-denied", response.Type)
}

func TestDenyAccessUnlessGranted_NoToken(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Setup Gin context without token
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Test DenyAccessUnlessGranted without token
	result := checker.DenyAccessUnlessGranted(c, "document", "read", "")

	assert.False(t, result)
	assert.Equal(t, http.StatusForbidden, w.Code)

	var response ProblemDetail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, response.Status)
	assert.Equal(t, "Access denied", response.Title)
	assert.Equal(t, "Authentication token not found in context", response.Detail)
	assert.Equal(t, "https://common-go.endor42.com/problems/access-denied", response.Type)
}

func TestDenyAccessUnlessGranted_InvalidTokenType(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Setup Gin context with invalid token type
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Set invalid token type in context
	c.Set("auth_token", "invalid-token-string")

	// Test DenyAccessUnlessGranted with invalid token
	result := checker.DenyAccessUnlessGranted(c, "document", "read", "")

	assert.False(t, result)
	assert.Equal(t, http.StatusForbidden, w.Code)

	var response ProblemDetail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, response.Status)
	assert.Equal(t, "Access denied", response.Title)
	assert.Equal(t, "Invalid authentication token type", response.Detail)
	assert.Equal(t, "https://common-go.endor42.com/problems/access-denied", response.Type)
}

func TestDenyAccessUnlessGranted_WithOrganisation(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Add a voter that grants permission
	voter := &MockVoter{ShouldGrant: true}
	checker.AddVoter(voter)

	// Setup Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Set auth_token with organisation in context
	mockUser := &MockUser{Identifier: "testuser"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-456"}
	c.Set("auth_token", mockToken)

	// Test DenyAccessUnlessGranted
	result := checker.DenyAccessUnlessGranted(c, "document", "read", "")

	assert.True(t, result)
	assert.Equal(t, http.StatusOK, w.Code)
}

// --- Ownership check tests ---

func TestHasPermission_OwnerEmpty_NoOwnershipCheck(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	// Owner is empty → ownership check is skipped, voter decides
	result := checker.HasPermission(voter.AuthorizationContext{
		Subject:      "user-1",
		Resource:     "iam:subjects",
		Action:       "delete",
		Organisation: "org-A",
		Owner:        "",
	})
	assert.True(t, result)
}

func TestHasPermission_OwnerMatchesOrganisation_Granted(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	// Owner matches Organisation → ownership check passes, voter decides
	result := checker.HasPermission(voter.AuthorizationContext{
		Subject:      "user-1",
		Resource:     "iam:subjects",
		Action:       "delete",
		Organisation: "org-A",
		Owner:        "org-A",
	})
	assert.True(t, result)
}

func TestHasPermission_OwnerMismatchOrganisation_Denied(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	// Voter would grant, but ownership mismatch should deny first
	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	result := checker.HasPermission(voter.AuthorizationContext{
		Subject:      "user-1",
		Resource:     "iam:subjects",
		Action:       "delete",
		Organisation: "org-A",
		Owner:        "org-B",
	})
	assert.False(t, result)
}

func TestDenyAccessUnlessGranted_OwnerMatches_Granted(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	mockUser := &MockUser{Identifier: "user-1"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-A"}
	c.Set("auth_token", mockToken)

	// Resource owner matches caller's org → should be granted
	result := checker.DenyAccessUnlessGranted(c, "iam:subjects", "delete", "org-A")

	assert.True(t, result)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDenyAccessUnlessGranted_OwnerMismatch_Denied(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	mockUser := &MockUser{Identifier: "user-1"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-A"}
	c.Set("auth_token", mockToken)

	// Resource owner is org-B but caller is org-A → cross-org access denied
	result := checker.DenyAccessUnlessGranted(c, "iam:subjects", "delete", "org-B")

	assert.False(t, result)
	assert.Equal(t, http.StatusForbidden, w.Code)

	var response ProblemDetail
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, response.Status)
	assert.Equal(t, "Access denied", response.Title)
}

func TestDenyAccessUnlessGranted_OwnerEmpty_NoOwnershipCheck(t *testing.T) {
	logger := zap.NewNop()
	checker := NewChecker(logger)

	v := &MockVoter{ShouldGrant: true}
	checker.AddVoter(v)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	mockUser := &MockUser{Identifier: "user-1"}
	mockToken := &MockToken{User: mockUser, Organisation: "org-A"}
	c.Set("auth_token", mockToken)

	// No resource owner → no ownership check, voter decides
	result := checker.DenyAccessUnlessGranted(c, "iam:subjects", "read", "")

	assert.True(t, result)
	assert.Equal(t, http.StatusOK, w.Code)
}
