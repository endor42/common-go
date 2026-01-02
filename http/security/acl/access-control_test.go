package acl

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestNewAccessControl(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	if acl == nil {
		t.Fatal("Expected AccessControlList to be created, got nil")
	}

	if acl.Logger != logger {
		t.Error("Expected logger to be set")
	}

	if acl.acl == nil {
		t.Error("Expected acl map to be initialized")
	}

	if acl.rules == nil {
		t.Error("Expected rules slice to be initialized")
	}

	if len(acl.rules) != 0 {
		t.Errorf("Expected rules to be empty, got %d rules", len(acl.rules))
	}
}

func TestAddRule(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	rule := Rule{
		Path:            "/api/users",
		Methods:         []string{"GET", "POST"},
		IsAuthenticated: true,
	}

	acl.AddRule(rule)

	if len(acl.rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(acl.rules))
	}

	if acl.rules[0].Path != "/api/users" {
		t.Errorf("Expected path to be /api/users, got %s", acl.rules[0].Path)
	}
}

func TestGenerateACLRuleMap(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Test with rule that has specific methods
	rule1 := Rule{
		Path:            "/api/users",
		Methods:         []string{"GET", "POST"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule1)

	if len(acl.acl["GET"]) != 1 {
		t.Errorf("Expected 1 rule for GET, got %d", len(acl.acl["GET"]))
	}

	if len(acl.acl["POST"]) != 1 {
		t.Errorf("Expected 1 rule for POST, got %d", len(acl.acl["POST"]))
	}

	if len(acl.acl["DELETE"]) != 0 {
		t.Errorf("Expected 0 rules for DELETE, got %d", len(acl.acl["DELETE"]))
	}

	// Test with rule that has no methods (should apply to all)
	rule2 := Rule{
		Path:            "/api/admin",
		Methods:         []string{},
		IsAuthenticated: true,
	}
	acl.AddRule(rule2)

	// All methods should now have at least 1 rule (the wildcard rule)
	for _, method := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"} {
		if len(acl.acl[method]) < 1 {
			t.Errorf("Expected at least 1 rule for %s, got %d", method, len(acl.acl[method]))
		}
	}
}

func TestApplyACL(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add a rule
	rule := Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	// Apply the ACL middleware
	middleware := acl.ApplyACL()
	middleware(c)

	// The middleware should call c.Next(), so we check that it didn't abort
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyACLNoMatch(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add a rule
	rule := Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request that doesn't match
	req, _ := http.NewRequest("GET", "/api/posts", nil)
	c.Request = req

	// Apply the ACL middleware
	middleware := acl.ApplyACL()
	middleware(c)

	// The middleware should still call c.Next() even with no match
	if c.IsAborted() {
		t.Error("Expected request to not be aborted even with no match")
	}
}

func TestVote(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	t.Run("No matching rules", func(t *testing.T) {
		matchedRules := make(map[int]Rule)
		result := acl.Vote(matchedRules)

		if result.Path != "" {
			t.Error("Expected empty rule when no matches")
		}
	})

	t.Run("Single matching rule", func(t *testing.T) {
		matchedRules := make(map[int]Rule)
		rule := Rule{
			Path:            "/api/users",
			Methods:         []string{"GET"},
			IsAuthenticated: true,
		}
		matchedRules[10] = rule

		result := acl.Vote(matchedRules)

		if result.Path != "/api/users" {
			t.Errorf("Expected path to be /api/users, got %s", result.Path)
		}
	})

	t.Run("Multiple matching rules - highest score wins", func(t *testing.T) {
		matchedRules := make(map[int]Rule)

		rule1 := Rule{
			Path:            "/api",
			Methods:         []string{"GET"},
			IsAuthenticated: false,
		}
		rule2 := Rule{
			Path:            "/api/users",
			Methods:         []string{"GET"},
			IsAuthenticated: true,
		}
		rule3 := Rule{
			Path:            "/api/users/123",
			Methods:         []string{"GET"},
			IsAuthenticated: true,
		}

		matchedRules[5] = rule1
		matchedRules[10] = rule2
		matchedRules[15] = rule3

		result := acl.Vote(matchedRules)

		if result.Path != "/api/users/123" {
			t.Errorf("Expected path to be /api/users/123 (highest score), got %s", result.Path)
		}
	})

	t.Run("Same path - explicit method vs wildcard method", func(t *testing.T) {
		matchedRules := make(map[int]Rule)

		// Rule with explicit method (should get +1 point for method match)
		ruleExplicit := Rule{
			Path:            "/api/users",
			Methods:         []string{"GET"},
			IsAuthenticated: true,
		}

		// Rule with no methods (wildcard - no method bonus)
		ruleWildcard := Rule{
			Path:            "/api/users",
			Methods:         []string{},
			IsAuthenticated: true,
		}

		// Both have same path length, but explicit method gets MethodPoints bonus
		// Score = len(path) + BasePoints + MethodPoints (if method matches)
		pathLength := len("/api/users")
		scoreWildcard := pathLength + BasePoints                // No method match bonus
		scoreExplicit := pathLength + BasePoints + MethodPoints // Has method match bonus

		matchedRules[scoreWildcard] = ruleWildcard
		matchedRules[scoreExplicit] = ruleExplicit

		result := acl.Vote(matchedRules)

		// The explicit method rule should win due to higher score
		if len(result.Methods) == 0 {
			t.Error("Expected rule with explicit method to win, got wildcard rule")
		}
		if result.Methods[0] != "GET" {
			t.Errorf("Expected explicit GET method rule to win, got %v", result.Methods)
		}
	})

	t.Run("Same path - multiple explicit methods vs wildcard", func(t *testing.T) {
		matchedRules := make(map[int]Rule)

		ruleExplicitMultiple := Rule{
			Path:            "/api/admin",
			Methods:         []string{"GET", "POST", "DELETE"},
			IsAuthenticated: true,
		}

		ruleWildcard := Rule{
			Path:            "/api/admin",
			Methods:         []string{},
			IsAuthenticated: false,
		}

		pathLength := len("/api/admin")
		scoreWildcard := pathLength + BasePoints
		scoreExplicit := pathLength + BasePoints + MethodPoints

		matchedRules[scoreWildcard] = ruleWildcard
		matchedRules[scoreExplicit] = ruleExplicitMultiple

		result := acl.Vote(matchedRules)

		if len(result.Methods) == 0 {
			t.Error("Expected rule with explicit methods to win, got wildcard rule")
		}
		if len(result.Methods) != 3 {
			t.Errorf("Expected rule with 3 methods to win, got %d methods", len(result.Methods))
		}
	})

	t.Run("Same path and method specificity - tie scenario", func(t *testing.T) {
		matchedRules := make(map[int]Rule)

		rule1 := Rule{
			Path:            "/api/data",
			Methods:         []string{"POST"},
			IsAuthenticated: true,
		}

		// Both rules would have identical scores, but map can only hold one per score
		// This tests that Vote handles this gracefully
		score := len("/api/data") + BasePoints + MethodPoints
		matchedRules[score] = rule1

		result := acl.Vote(matchedRules)

		if result.Path != "/api/data" {
			t.Errorf("Expected path to be /api/data, got %s", result.Path)
		}
		if len(result.Methods) == 0 || result.Methods[0] != "POST" {
			t.Error("Expected POST method in result")
		}
	})
}

func TestApplyACLWithMultipleRules(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add multiple rules with different specificity
	rule1 := Rule{
		Path:            "^/api",
		Methods:         []string{"GET"},
		IsAuthenticated: false,
	}
	rule2 := Rule{
		Path:            "^/api/users",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule1)
	acl.AddRule(rule2)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	// Apply the ACL middleware
	middleware := acl.ApplyACL()
	middleware(c)

	// The middleware should call c.Next()
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyACLWithDifferentMethods(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add rules for different methods
	rule := Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET", "POST"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	testCases := []struct {
		name   string
		method string
		path   string
	}{
		{"GET request", "GET", "/api/users"},
		{"POST request", "POST", "/api/users"},
		{"PUT request", "PUT", "/api/users"},
		{"DELETE request", "DELETE", "/api/users"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			req, _ := http.NewRequest(tc.method, tc.path, nil)
			c.Request = req

			middleware := acl.ApplyACL()
			middleware(c)

			if c.IsAborted() {
				t.Error("Expected request to not be aborted")
			}
		})
	}
}

func TestGenerateACLRuleMapWithInvalidMethod(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add a rule with an invalid method
	rule := Rule{
		Path:            "/api/users",
		Methods:         []string{"INVALID_METHOD"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	// The rule should not be added to any valid method
	for _, method := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"} {
		if len(acl.acl[method]) != 0 {
			t.Errorf("Expected 0 rules for %s with invalid method, got %d", method, len(acl.acl[method]))
		}
	}
}

func TestApplyACLStoresRuleInContext(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add a rule
	rule := Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	// Apply the ACL middleware
	middleware := acl.ApplyACL()
	middleware(c)

	// Check if the rule was stored in the context
	ruleValue, exists := c.Get(SelectedRuleKey)
	if !exists {
		t.Fatal("Expected selected rule to be stored in context")
	}

	selectedRule, ok := ruleValue.(Rule)
	if !ok {
		t.Fatal("Expected context value to be of type Rule")
	}

	if selectedRule.Path != "^/api/users$" {
		t.Errorf("Expected path to be ^/api/users$, got %s", selectedRule.Path)
	}

	if !selectedRule.IsAuthenticated {
		t.Error("Expected IsAuthenticated to be true")
	}
}

func TestApplyACLNoRuleStoredWhenNoMatch(t *testing.T) {
	logger := zap.NewNop()
	acl := NewAccessControl(logger)

	// Add a rule
	rule := Rule{
		Path:            "^/api/users$",
		Methods:         []string{"GET"},
		IsAuthenticated: true,
	}
	acl.AddRule(rule)

	// Create a test Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create a test request that doesn't match
	req, _ := http.NewRequest("GET", "/api/posts", nil)
	c.Request = req

	// Apply the ACL middleware
	middleware := acl.ApplyACL()
	middleware(c)

	// Check that no rule was stored in the context
	_, exists := c.Get(SelectedRuleKey)
	if exists {
		t.Error("Expected no rule to be stored in context when no match")
	}
}
