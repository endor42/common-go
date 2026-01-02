package firewall

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/acl"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestNewFirewall(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall(logger)

	if fw == nil {
		t.Fatal("Expected Firewall to be created, got nil")
	}

	if fw.Logger != logger {
		t.Error("Expected logger to be set")
	}
}

func TestApplyFirewallWithoutACLRule(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall(logger)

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
	fw := NewFirewall(logger)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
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

	// The middleware should not abort the request
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyFirewallWithUnauthenticatedRule(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall(logger)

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

func TestApplyFirewallWithInvalidRuleType(t *testing.T) {
	logger := zap.NewNop()
	fw := NewFirewall(logger)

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
	fw := NewFirewall(logger)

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

	// Create a test request
	req, _ := http.NewRequest("POST", "/api/admin", nil)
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

	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}
