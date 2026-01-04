package security

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/http/security/firewall"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func TestNewSecurity(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	if sec == nil {
		t.Fatal("Expected Security to be created, got nil")
	}

	if sec.ACL == nil {
		t.Error("Expected ACL to be initialized")
	}

	if sec.Firewalls == nil {
		t.Error("Expected Firewalls slice to be initialized")
	}

	if len(sec.Firewalls) != 0 {
		t.Errorf("Expected Firewalls to be empty, got %d firewalls", len(sec.Firewalls))
	}

	if sec.Logger != logger {
		t.Error("Expected logger to be set")
	}
}

func TestRegisterFirewall(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Create a firewall manually
	fw := firewall.NewFirewall("custom-firewall", logger)
	fw.Weight = 42
	fw.Security = false

	// Register it with Security
	sec.RegisterFirewall(fw)

	if len(sec.Firewalls) != 1 {
		t.Errorf("Expected 1 firewall, got %d", len(sec.Firewalls))
	}

	if sec.Firewalls[0].Name != "custom-firewall" {
		t.Errorf("Expected firewall name to be 'custom-firewall', got %s", sec.Firewalls[0].Name)
	}

	if sec.Firewalls[0].Weight != 42 {
		t.Errorf("Expected weight 42, got %d", sec.Firewalls[0].Weight)
	}

	if sec.Firewalls[0].Security != false {
		t.Error("Expected Security to be false")
	}
}

func TestRegisterFirewallWithPattern(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Create a firewall with pattern
	fw, err := firewall.NewFirewallWithWeightAndPattern("api-firewall", -50, "^/api/", logger)
	if err != nil {
		t.Fatalf("Failed to create firewall: %v", err)
	}

	// Register it
	sec.RegisterFirewall(fw)

	if len(sec.Firewalls) != 1 {
		t.Errorf("Expected 1 firewall, got %d", len(sec.Firewalls))
	}

	if sec.Firewalls[0].Pattern != "^/api/" {
		t.Errorf("Expected pattern '^/api/', got %s", sec.Firewalls[0].Pattern)
	}

	if sec.Firewalls[0].Weight != -50 {
		t.Errorf("Expected weight -50, got %d", sec.Firewalls[0].Weight)
	}
}

func TestRegisterMultipleFirewalls(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Register multiple firewalls
	fw1 := firewall.NewFirewall("firewall-1", logger)
	fw2 := firewall.NewFirewallWithWeight("firewall-2", 10, logger)
	fw3 := firewall.NewFirewallWithWeight("firewall-3", -5, logger)

	sec.RegisterFirewall(fw1)
	sec.RegisterFirewall(fw2)
	sec.RegisterFirewall(fw3)

	if len(sec.Firewalls) != 3 {
		t.Errorf("Expected 3 firewalls, got %d", len(sec.Firewalls))
	}

	// Verify they're in the order they were registered
	if sec.Firewalls[0].Name != "firewall-1" {
		t.Errorf("Expected first firewall to be 'firewall-1', got %s", sec.Firewalls[0].Name)
	}
	if sec.Firewalls[1].Name != "firewall-2" {
		t.Errorf("Expected second firewall to be 'firewall-2', got %s", sec.Firewalls[1].Name)
	}
	if sec.Firewalls[2].Name != "firewall-3" {
		t.Errorf("Expected third firewall to be 'firewall-3', got %s", sec.Firewalls[2].Name)
	}
}

func TestAddFirewall(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	fw := sec.AddFirewall("test-firewall")

	if fw == nil {
		t.Fatal("Expected firewall to be returned")
	}

	if len(sec.Firewalls) != 1 {
		t.Errorf("Expected 1 firewall, got %d", len(sec.Firewalls))
	}

	if fw.Name != "test-firewall" {
		t.Errorf("Expected firewall name to be 'test-firewall', got %s", fw.Name)
	}

	if fw.Weight != firewall.DefaultWeight {
		t.Errorf("Expected default weight %d, got %d", firewall.DefaultWeight, fw.Weight)
	}
}

func TestAddFirewallWithWeight(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	fw := sec.AddFirewallWithWeight("weighted-firewall", 10)

	if fw == nil {
		t.Fatal("Expected firewall to be returned")
	}

	if len(sec.Firewalls) != 1 {
		t.Errorf("Expected 1 firewall, got %d", len(sec.Firewalls))
	}

	if fw.Name != "weighted-firewall" {
		t.Errorf("Expected firewall name to be 'weighted-firewall', got %s", fw.Name)
	}

	if fw.Weight != 10 {
		t.Errorf("Expected weight 10, got %d", fw.Weight)
	}
}

func TestAddMultipleFirewalls(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	sec.AddFirewall("firewall-1")
	sec.AddFirewallWithWeight("firewall-2", 5)
	sec.AddFirewallWithWeight("firewall-3", -10)

	if len(sec.Firewalls) != 3 {
		t.Errorf("Expected 3 firewalls, got %d", len(sec.Firewalls))
	}
}

func TestGetSortedFirewalls(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add firewalls in random order
	sec.AddFirewallWithWeight("high-priority", -10)
	sec.AddFirewall("default")
	sec.AddFirewallWithWeight("low-priority", 20)
	sec.AddFirewallWithWeight("medium-priority", 5)

	sorted := sec.GetSortedFirewalls()

	if len(sorted) != 4 {
		t.Errorf("Expected 4 firewalls, got %d", len(sorted))
	}

	// Verify order: -10, 0, 5, 20
	expectedOrder := []struct {
		name   string
		weight int
	}{
		{"high-priority", -10},
		{"default", 0},
		{"medium-priority", 5},
		{"low-priority", 20},
	}

	for i, expected := range expectedOrder {
		if sorted[i].Name != expected.name {
			t.Errorf("Expected firewall at position %d to be %s, got %s", i, expected.name, sorted[i].Name)
		}
		if sorted[i].Weight != expected.weight {
			t.Errorf("Expected weight at position %d to be %d, got %d", i, expected.weight, sorted[i].Weight)
		}
	}
}

func TestGetSortedFirewallsWithNegativeWeights(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	sec.AddFirewallWithWeight("auth", -100)
	sec.AddFirewallWithWeight("rate-limit", -50)
	sec.AddFirewallWithWeight("logging", 100)

	sorted := sec.GetSortedFirewalls()

	// Should be ordered: -100, -50, 100
	if sorted[0].Weight != -100 {
		t.Errorf("Expected first firewall weight to be -100, got %d", sorted[0].Weight)
	}
	if sorted[1].Weight != -50 {
		t.Errorf("Expected second firewall weight to be -50, got %d", sorted[1].Weight)
	}
	if sorted[2].Weight != 100 {
		t.Errorf("Expected third firewall weight to be 100, got %d", sorted[2].Weight)
	}
}

func TestApplyFirewalls(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	sec.AddFirewallWithWeight("first", -10)
	sec.AddFirewall("second")
	sec.AddFirewallWithWeight("third", 10)

	handler := sec.ApplyFirewalls()

	if handler == nil {
		t.Error("Expected handler to be returned")
	}
}

func TestApplyFirewallsEmptyList(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	handler := sec.ApplyFirewalls()

	if handler == nil {
		t.Error("Expected handler to be returned even with empty firewall list")
	}
}

func TestGetSortedFirewallsDoesNotModifyOriginal(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	sec.AddFirewallWithWeight("third", 10)
	sec.AddFirewallWithWeight("first", -10)
	sec.AddFirewall("second")

	// Get sorted firewalls
	sorted := sec.GetSortedFirewalls()

	// Original order should be preserved in sec.Firewalls
	if sec.Firewalls[0].Name != "third" {
		t.Errorf("Expected first firewall in original list to be 'third', got %s", sec.Firewalls[0].Name)
	}

	// Sorted should be in weight order
	if sorted[0].Name != "first" {
		t.Errorf("Expected first firewall in sorted list to be 'first', got %s", sorted[0].Name)
	}
}

func TestFirewallWeightConstants(t *testing.T) {
	if firewall.DefaultWeight != 0 {
		t.Errorf("Expected DefaultWeight to be 0, got %d", firewall.DefaultWeight)
	}
}

func TestAddFirewallWithPattern(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	fw, err := sec.AddFirewallWithPattern("api-firewall", "^/api/")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw == nil {
		t.Fatal("Expected firewall to be returned")
	}

	if fw.Name != "api-firewall" {
		t.Errorf("Expected name 'api-firewall', got %s", fw.Name)
	}

	if fw.Pattern != "^/api/" {
		t.Errorf("Expected pattern '^/api/', got %s", fw.Pattern)
	}

	if fw.Weight != firewall.DefaultWeight {
		t.Errorf("Expected default weight %d, got %d", firewall.DefaultWeight, fw.Weight)
	}
}

func TestAddFirewallWithWeightAndPattern(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	fw, err := sec.AddFirewallWithWeightAndPattern("admin-firewall", -50, "^/admin/")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if fw == nil {
		t.Fatal("Expected firewall to be returned")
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

func TestAddFirewallWithInvalidPattern(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	_, err := sec.AddFirewallWithPattern("bad-firewall", "[invalid(")

	if err == nil {
		t.Error("Expected error for invalid regex pattern")
	}
}

func TestApplyFirewallsWithPatternMatching(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add firewalls with different patterns
	// Note: Since "first match wins", specific patterns should be added first
	// and catch-all firewall should be added last as fallback
	sec.AddFirewallWithPattern("api-firewall", "^/api/")     // Specific pattern (weight: 0)
	sec.AddFirewallWithPattern("admin-firewall", "^/admin/") // Specific pattern (weight: 0)
	sec.AddFirewall("default-firewall")                      // Catch-all, used as fallback (weight: 0)

	gin.SetMode(gin.TestMode)

	tests := []struct {
		path             string
		expectedFirewall string
	}{
		{"/api/users", "api-firewall"},        // Matches api-firewall (first match wins)
		{"/admin/settings", "admin-firewall"}, // Matches admin-firewall (first match wins)
		{"/public/info", "default-firewall"},  // No pattern match, uses catch-all
		{"/other/path", "default-firewall"},   // No pattern match, uses catch-all
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest("GET", tt.path, nil)
			c.Request = req

			handler := sec.ApplyFirewalls()
			handler(c)

			// Check if the correct firewall was selected
			if fw, exists := c.Get(firewall.SelectedFirewallKey); exists {
				if selectedFw, ok := fw.(*firewall.Firewall); ok {
					if selectedFw.Name != tt.expectedFirewall {
						t.Errorf("Expected firewall %s, got %s", tt.expectedFirewall, selectedFw.Name)
					}
				} else {
					t.Error("Failed to cast selected firewall")
				}
			} else {
				t.Error("No firewall was selected")
			}
		})
	}
}

func TestApplyFirewallsFirstMatchWins(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add multiple firewalls that match the same path
	// The first one (by weight order) should win
	sec.AddFirewallWithWeightAndPattern("first", -100, "^/api/")
	sec.AddFirewallWithWeightAndPattern("second", -50, "^/api/")
	sec.AddFirewallWithWeightAndPattern("third", 0, "^/api/users")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	handler := sec.ApplyFirewalls()
	handler(c)

	// The first matching firewall (by weight) should be selected
	if fw, exists := c.Get(firewall.SelectedFirewallKey); exists {
		if selectedFw, ok := fw.(*firewall.Firewall); ok {
			if selectedFw.Name != "first" {
				t.Errorf("Expected 'first' firewall to win (first match), got %s", selectedFw.Name)
			}
		} else {
			t.Error("Failed to cast selected firewall")
		}
	} else {
		t.Error("No firewall was selected")
	}
}

func TestApplyFirewallsNoMatch(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add firewalls with specific patterns only
	sec.AddFirewallWithPattern("api-firewall", "^/api/")
	sec.AddFirewallWithPattern("admin-firewall", "^/admin/")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest("GET", "/public/info", nil)
	c.Request = req

	handler := sec.ApplyFirewalls()
	handler(c)

	// No firewall should be selected
	if _, exists := c.Get(firewall.SelectedFirewallKey); exists {
		t.Error("Expected no firewall to be selected")
	}
}

func TestApplyFirewallsWithEmptyList(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest("GET", "/api/users", nil)
	c.Request = req

	handler := sec.ApplyFirewalls()
	handler(c)

	// No firewall should be selected
	if _, exists := c.Get(firewall.SelectedFirewallKey); exists {
		t.Error("Expected no firewall to be selected with empty list")
	}

	// Request should not be aborted
	if c.IsAborted() {
		t.Error("Expected request to not be aborted")
	}
}

func TestApplyFirewallsCatchAllFallback(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add specific patterns first, then catch-all
	sec.AddFirewallWithWeightAndPattern("api-firewall", -100, "^/api/")
	sec.AddFirewallWithWeightAndPattern("admin-firewall", -50, "^/admin/")
	sec.AddFirewall("catch-all") // No pattern, acts as fallback

	gin.SetMode(gin.TestMode)

	tests := []struct {
		path             string
		expectedFirewall string
		description      string
	}{
		{"/api/users", "api-firewall", "Should match specific api pattern"},
		{"/admin/settings", "admin-firewall", "Should match specific admin pattern"},
		{"/public/info", "catch-all", "Should fall back to catch-all"},
		{"/other/path", "catch-all", "Should fall back to catch-all"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest("GET", tt.path, nil)
			c.Request = req

			handler := sec.ApplyFirewalls()
			handler(c)

			if fw, exists := c.Get(firewall.SelectedFirewallKey); exists {
				if selectedFw, ok := fw.(*firewall.Firewall); ok {
					if selectedFw.Name != tt.expectedFirewall {
						t.Errorf("Expected firewall %s, got %s", tt.expectedFirewall, selectedFw.Name)
					}
				} else {
					t.Error("Failed to cast selected firewall")
				}
			} else {
				t.Error("No firewall was selected")
			}
		})
	}
}

func TestApplyFirewallsMultipleCatchAlls(t *testing.T) {
	logger := zap.NewNop()
	sec := NewSecurity(logger)

	// Add multiple catch-all firewalls with different weights
	// The first one (by weight) should be used
	sec.AddFirewallWithWeight("catch-all-high-priority", -100) // First by weight
	sec.AddFirewallWithWeight("catch-all-low-priority", 100)   // Last by weight
	sec.AddFirewallWithPattern("api-firewall", "^/api/")       // Specific pattern

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest("GET", "/public/info", nil)
	c.Request = req

	handler := sec.ApplyFirewalls()
	handler(c)

	// The first catch-all (by weight) should be selected
	if fw, exists := c.Get(firewall.SelectedFirewallKey); exists {
		if selectedFw, ok := fw.(*firewall.Firewall); ok {
			if selectedFw.Name != "catch-all-high-priority" {
				t.Errorf("Expected 'catch-all-high-priority' to be selected, got %s", selectedFw.Name)
			}
		} else {
			t.Error("Failed to cast selected firewall")
		}
	} else {
		t.Error("No firewall was selected")
	}
}
