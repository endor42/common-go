package firewall

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/authenticator"
	"github.com/endor42/common-go/http/security/authenticator/bearer"
	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestNewFirewall(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	if fw == nil {
		t.Fatal("Expected Firewall to be created, got nil")
	}

	if fw.Logger != logger {
		t.Error("Expected logger to be set")
	}

	if fw.Name != "test-firewall" {
		t.Errorf("Expected name to be 'test-firewall', got %s", fw.Name)
	}

	if fw.Weight != DefaultWeight {
		t.Errorf("Expected default weight %d, got %d", DefaultWeight, fw.Weight)
	}
}

func TestNewFirewallWithWeight(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewallWithWeight("weighted-firewall", 10, logger)

	if fw == nil {
		t.Fatal("Expected Firewall to be created, got nil")
	}

	if fw.Name != "weighted-firewall" {
		t.Errorf("Expected name to be 'weighted-firewall', got %s", fw.Name)
	}

	if fw.Weight != 10 {
		t.Errorf("Expected weight 10, got %d", fw.Weight)
	}
}

func TestNewFirewallWithNegativeWeight(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewallWithWeight("high-priority", -100, logger)

	if fw.Weight != -100 {
		t.Errorf("Expected weight -100, got %d", fw.Weight)
	}
}

func TestNewFirewallWithPattern(t *testing.T) {
	logger := zap.NewNop()
	fw, err := NewFirewallWithPattern("api-firewall", "^/api/", logger)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw == nil {
		t.Fatal("Expected firewall to be created")
	}

	if fw.Name != "api-firewall" {
		t.Errorf("Expected name 'api-firewall', got %s", fw.Name)
	}

	if fw.Pattern != "^/api/" {
		t.Errorf("Expected pattern '^/api/', got %s", fw.Pattern)
	}

	if fw.Weight != DefaultWeight {
		t.Errorf("Expected default weight %d, got %d", DefaultWeight, fw.Weight)
	}
}

func TestNewFirewallWithWeightAndPattern(t *testing.T) {
	logger := zap.NewNop()
	fw, err := NewFirewallWithWeightAndPattern("admin-firewall", -50, "^/admin/", logger)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw.Name != "admin-firewall" {
		t.Errorf("Expected name 'admin-firewall', got %s", fw.Name)
	}

	if fw.Pattern != "^/admin/" {
		t.Errorf("Expected pattern '^/admin/', got %s", fw.Pattern)
	}

	if fw.Weight != -50 {
		t.Errorf("Expected weight -50, got %d", fw.Weight)
	}
}

func TestNewFirewallWithInvalidPattern(t *testing.T) {
	logger := zap.NewNop()
	_, err := NewFirewallWithPattern("bad-firewall", "[invalid(", logger)

	if err == nil {
		t.Error("Expected error for invalid regex pattern")
	}
}

func TestSetPattern(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	err := fw.SetPattern("^/api/")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw.Pattern != "^/api/" {
		t.Errorf("Expected pattern '^/api/', got %s", fw.Pattern)
	}
}

func TestSetPatternInvalid(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	err := fw.SetPattern("[invalid(")
	if err == nil {
		t.Error("Expected error for invalid regex pattern")
	}
}

func TestSetPatternEmpty(t *testing.T) {
	logger := zap.NewNop()
	fw, _ := NewFirewallWithPattern("test-firewall", "^/api/", logger)

	err := fw.SetPattern("")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw.Pattern != "" {
		t.Errorf("Expected empty pattern, got %s", fw.Pattern)
	}
}

func TestMatchesPath(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name     string
		pattern  string
		path     string
		expected bool
	}{
		{"Exact match", "^/api/users$", "/api/users", true},
		{"Prefix match", "^/api/", "/api/users", true},
		{"No match", "^/api/", "/admin/users", false},
		{"Complex pattern", "^/api/v[0-9]+/users$", "/api/v1/users", true},
		{"Complex no match", "^/api/v[0-9]+/users$", "/api/users", false},
		{"Empty pattern matches all", "", "/any/path", true},
		{"Empty pattern matches all 2", "", "/another/path", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fw *Firewall
			var err error

			if tt.pattern == "" {
				fw = NewFirewall("test-firewall", logger)
			} else {
				fw, err = NewFirewallWithPattern("test-firewall", tt.pattern, logger)
				if err != nil {
					t.Fatalf("Failed to create firewall: %v", err)
				}
			}

			result := fw.MatchesPath(tt.path)
			if result != tt.expected {
				t.Errorf("Expected MatchesPath(%s) to be %v, got %v", tt.path, tt.expected, result)
			}
		})
	}
}

func TestApplyFirewallWithoutACLRule(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	// Apply the firewall middleware without an ACL rule in context
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should not abort the request
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyFirewallWithACLRule(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("auth-firewall", logger)

	// Set up authentication manager with user provider
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("testuser", "test-token-123", []string{"ROLE_USER"}, true, "test-namespace")

	authManager := authenticator.NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(bearer.NewBearerTokenAuthenticator(logger))

	// Set the authentication manager on the firewall
	fw.SetAuthenticationManager(authManager)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request with Bearer token
	// Note: Namespace is now retrieved from the user object, not from headers
	req, _ := http.NewRequest("GET", "/api/users", nil)
	req.Header.Set("Authorization", "Bearer test-token-123")
	c.Request = req

	// Store an ACL rule in the context (simulating what ACL middleware does)
	rule := acl.Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	c.Set(acl.SelectedRuleKey, rule)

	// Apply the firewall middleware
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should not abort the request (authentication should succeed)
	if c.IsAborted() {
		t.Error("Expected request to not be aborted with valid authentication")
	}

	// Verify the user was stored in context
	if userValue, exists := c.Get("user"); !exists {
		t.Error("Expected user to be stored in context after successful authentication")
	} else if u, ok := userValue.(user.UserInterface); !ok {
		t.Error("Expected user in context to be of type UserInterface")
	} else if u.GetUserIdentifier() != "testuser" {
		t.Errorf("Expected user identifier to be 'testuser', got %s", u.GetUserIdentifier())
	}
}

func TestApplyFirewallWithUnauthenticatedRule(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("public-firewall", logger)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/public", nil)
	c.Request = req

	// Store an ACL rule that doesn't require authentication
	rule := acl.Rule{
		Path:            "^/api/public$",
		Methods:         []string{"GET"},
		IsAuthenticated: false,
	}
	c.Set(acl.SelectedRuleKey, rule)

	// Apply the firewall middleware
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should not abort the request
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyFirewallWithAuthenticationRequiredButNoAuthManager(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("no-auth-manager-firewall", logger)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/secure", nil)
	c.Request = req

	// Store an ACL rule that requires authentication
	rule := acl.Rule{
		Path:            "^/api/secure$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	c.Set(acl.SelectedRuleKey, rule)

	// Apply the firewall middleware (no authentication manager configured)
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should abort the request with 401
	if !c.IsAborted() {
		t.Error("Expected request to be aborted when authentication is required but no auth manager is configured")
	}

	if w.Code != 401 {
		t.Errorf("Expected status code 401, got %d", w.Code)
	}
}

func TestApplyFirewallWithAuthenticationFailure(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("auth-failure-firewall", logger)

	// Set up authentication manager with user provider
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("testuser", "valid-token", []string{"ROLE_USER"}, true, "test-namespace")

	authManager := authenticator.NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(bearer.NewBearerTokenAuthenticator(logger))

	// Set the authentication manager on the firewall
	fw.SetAuthenticationManager(authManager)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request with invalid Bearer token
	req, _ := http.NewRequest("GET", "/api/users", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	c.Request = req

	// Store an ACL rule that requires authentication
	rule := acl.Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	c.Set(acl.SelectedRuleKey, rule)

	// Apply the firewall middleware
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should abort the request with 401
	if !c.IsAborted() {
		t.Error("Expected request to be aborted when authentication fails")
	}

	if w.Code != 401 {
		t.Errorf("Expected status code 401, got %d", w.Code)
	}
}

func TestApplyFirewallWithInvalidRuleType(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	// Store an invalid type in the context
	c.Set(acl.SelectedRuleKey, "invalid_rule_type")

	// Apply the firewall middleware
	middleware := fw.ApplyFirewall()
	middleware(c)

	// The middleware should not abort the request even with invalid type
	if c.IsAborted() {
		t.Error("Expected request to not be aborted even with invalid rule type")
	}
}

func TestApplyFirewallIntegrationWithACL(t *testing.T) {
	logger := zap.NewNop()
	aclInstance := acl.NewAccessControl(logger)
	fw := NewFirewall("integration-firewall", logger)

	// Set up authentication manager with user provider
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("admin", "admin-token-456", []string{"ROLE_ADMIN"}, true, "test-namespace")

	authManager := authenticator.NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(bearer.NewBearerTokenAuthenticator(logger))

	// Set the authentication manager on the firewall
	fw.SetAuthenticationManager(authManager)

	// Add a rule to ACL
	rule := acl.Rule{
		Path:            "^/api/admin$",
		Methods:         []string{"POST"},
		IsAuthenticated: true,
	}
	aclInstance.AddRule(rule)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request with Bearer token
	// Note: Namespace is now retrieved from the user object, not from headers
	req, _ := http.NewRequest("POST", "/api/admin", nil)
	req.Header.Set("Authorization", "Bearer admin-token-456")
	c.Request = req

	// Apply ACL middleware first
	aclMiddleware := aclInstance.ApplyACL()
	aclMiddleware(c)

	// Verify ACL stored the rule
	ruleValue, exists := c.Get(acl.SelectedRuleKey)
	if !exists {
		t.Fatal("Expected ACL to store rule in context")
	}

	// Apply Firewall middleware
	firewallMiddleware := fw.ApplyFirewall()
	firewallMiddleware(c)

	// Verify the firewall processed the rule
	selectedRule, ok := ruleValue.(acl.Rule)
	if !ok {
		t.Fatal("Expected rule to be of type acl.Rule")
	}

	if !selectedRule.IsAuthenticated {
		t.Error("Expected rule to require authentication")
	}

	// The request should not be aborted (authentication should succeed)
	if c.IsAborted() {
		t.Error("Expected request to not be aborted with valid authentication")
	}

	// Verify the user was stored in context
	if userValue, exists := c.Get("user"); !exists {
		t.Error("Expected user to be stored in context after successful authentication")
	} else if u, ok := userValue.(user.UserInterface); !ok {
		t.Error("Expected user in context to be of type UserInterface")
	} else if u.GetUserIdentifier() != "admin" {
		t.Errorf("Expected user identifier to be 'admin', got %s", u.GetUserIdentifier())
	}
}

// TestSecurityPropertyDefaultValue tests that Security is true by default
func TestSecurityPropertyDefaultValue(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	if !fw.Security {
		t.Error("Expected Security to be true by default")
	}

	if !fw.GetSecurity() {
		t.Error("Expected GetSecurity() to return true by default")
	}
}

// TestSetSecurity tests the SetSecurity method
func TestSetSecurity(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	// Initially true
	if !fw.GetSecurity() {
		t.Error("Expected Security to be true by default")
	}

	// Disable security
	fw.SetSecurity(false)
	if fw.GetSecurity() {
		t.Error("Expected Security to be false after SetSecurity(false)")
	}

	// Re-enable security
	fw.SetSecurity(true)
	if !fw.GetSecurity() {
		t.Error("Expected Security to be true after SetSecurity(true)")
	}
}

// TestApplyFirewallWithSecurityDisabled tests that authentication is skipped when Security is false
func TestApplyFirewallWithSecurityDisabled(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	// Disable security
	fw.SetSecurity(false)

	// Create ACL rule that requires authentication
	rule := acl.Rule{
		Path:            "^/api/users",
		Methods:         []string{"GET"},
		IsAuthenticated: true, // Authentication required
	}

	// Setup Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/users", nil)

	// Store ACL rule in context
	c.Set(acl.SelectedRuleKey, rule)

	// Apply firewall (should skip authentication because Security is false)
	handler := fw.ApplyFirewall()
	handler(c)

	// Verify request was not aborted (no authentication was performed)
	if c.IsAborted() {
		t.Error("Expected request to not be aborted when Security is disabled")
	}

	// Verify no user was stored in context (authentication was skipped)
	if _, exists := c.Get("user"); exists {
		t.Error("Expected no user in context when Security is disabled")
	}
}

// TestApplyFirewallWithSecurityEnabledAndAuthRequired tests authentication when Security is true
func TestApplyFirewallWithSecurityEnabledAndAuthRequired(t *testing.T) {
	logger := zap.NewNop()

	// Create user provider
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("admin", "token-123", []string{"ROLE_ADMIN"}, true, "test-namespace")

	// Create authentication manager
	authManager := authenticator.NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(bearer.NewBearerTokenAuthenticator(logger))

	// Create firewall with security enabled (default)
	fw := NewFirewall("test-firewall", logger)
	fw.SetAuthenticationManager(authManager)

	// Create ACL rule that requires authentication
	rule := acl.Rule{
		Path:            "^/api/users",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}

	// Setup Gin context with valid token
	// Note: Namespace is now retrieved from the user object, not from headers
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/users", nil)
	c.Request.Header.Set("Authorization", "Bearer token-123")

	// Store ACL rule in context
	c.Set(acl.SelectedRuleKey, rule)

	// Apply firewall (should perform authentication)
	handler := fw.ApplyFirewall()
	handler(c)

	// Verify request was not aborted (authentication succeeded)
	if c.IsAborted() {
		t.Error("Expected request to not be aborted with valid credentials")
	}

	// Verify user was stored in context
	if userValue, exists := c.Get("user"); !exists {
		t.Error("Expected user to be stored in context after successful authentication")
	} else if u, ok := userValue.(user.UserInterface); !ok {
		t.Error("Expected user in context to be of type UserInterface")
	} else if u.GetUserIdentifier() != "admin" {
		t.Errorf("Expected user identifier to be 'admin', got %s", u.GetUserIdentifier())
	}
}

// TestApplyFirewallWithSecurityEnabledButACLDoesNotRequireAuth tests that authentication is skipped when ACL rule doesn't require it
func TestApplyFirewallWithSecurityEnabledButACLDoesNotRequireAuth(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall("test-firewall", logger)

	// Security is enabled by default, but we don't set an authentication manager
	// This is OK because the ACL rule doesn't require authentication

	// Create ACL rule that does NOT require authentication
	rule := acl.Rule{
		Path:            "^/api/public",
		Methods:         []string{"GET"},
		IsAuthenticated: false, // No authentication required
	}

	// Setup Gin context without any token
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/public", nil)

	// Store ACL rule in context
	c.Set(acl.SelectedRuleKey, rule)

	// Apply firewall (should skip authentication because ACL rule doesn't require it)
	handler := fw.ApplyFirewall()
	handler(c)

	// Verify request was not aborted
	if c.IsAborted() {
		t.Error("Expected request to not be aborted when ACL rule doesn't require authentication")
	}

	// Verify no user was stored in context (authentication was skipped)
	if _, exists := c.Get("user"); exists {
		t.Error("Expected no user in context when authentication is not required")
	}
}
