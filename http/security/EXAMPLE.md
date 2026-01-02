# ACL and Pattern-Based Firewalls Integration Example

This document demonstrates how the ACL (Access Control List) and pattern-based Firewall middleware work together.

## How It Works

1. **ACL Middleware** runs first and:
   - Matches incoming requests against defined rules
   - Selects the best matching rule using the Vote algorithm
   - Stores the selected rule in the Gin context using `acl.SelectedRuleKey`

2. **Firewall Selector Middleware** runs second and:
   - Evaluates all firewalls in weight order (lowest to highest)
   - Checks each firewall's pattern against the request path
   - Selects the **first matching firewall** (first match wins)
   - Falls back to the **first catch-all firewall** if no patterns match
   - Executes only the selected firewall
   - The selected firewall retrieves the ACL rule from context
   - Makes security decisions based on the rule properties (e.g., `IsAuthenticated`)

## Code Example - Single Firewall

```go
package main

import (
    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/acl"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()

    // Create Security instance (includes ACL and Firewalls)
    sec := security.NewSecurity(logger)

    // Add a single firewall with default weight (0)
    sec.AddFirewall("auth-firewall")

    // Define ACL rules
    publicRule := acl.Rule{
        Path:            "^/api/public",
        Methods:         []string{"GET"},
        IsAuthenticated: false,
    }

    protectedRule := acl.Rule{
        Path:            "^/api/users",
        Methods:         []string{"GET", "POST"},
        IsAuthenticated: true,
    }

    adminRule := acl.Rule{
        Path:            "^/api/admin",
        Methods:         []string{}, // All methods
        IsAuthenticated: true,
    }

    // Add rules to ACL
    sec.ACL.AddRule(publicRule)
    sec.ACL.AddRule(protectedRule)
    sec.ACL.AddRule(adminRule)

    // Setup Gin router
    router := gin.Default()

    // Register middleware: ACL first, then firewall selector
    router.Use(sec.ACL.ApplyACL())
    router.Use(sec.ApplyFirewalls())

    // Define routes
    router.GET("/api/public/info", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Public endpoint"})
    })

    router.GET("/api/users", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "User list"})
    })

    router.POST("/api/admin/settings", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Admin settings"})
    })

    router.Run(":8080")
}
```

## Code Example - Multiple Pattern-Based Firewalls

```go
package main

import (
    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/acl"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()

    // Create Security instance
    sec := security.NewSecurity(logger)

    // Add firewalls with patterns
    // Note: First match wins, so add high-priority patterns with lower weights first
    sec.AddFirewallWithWeightAndPattern("admin-auth", -100, "^/admin/")     // Highest priority (weight: -100)
    sec.AddFirewallWithWeightAndPattern("api-auth", -50, "^/api/")          // High priority (weight: -50)
    sec.AddFirewallWithWeightAndPattern("public-firewall", -10, "^/public/") // Medium priority (weight: -10)
    sec.AddFirewall("default-firewall")                                      // Catch-all fallback (weight: 0)

    // Define ACL rules
    sec.ACL.AddRule(acl.Rule{
        Path:            "^/api/public",
        Methods:         []string{"GET"},
        IsAuthenticated: false,
    })

    sec.ACL.AddRule(acl.Rule{
        Path:            "^/api/users",
        Methods:         []string{"GET", "POST"},
        IsAuthenticated: true,
    })

    sec.ACL.AddRule(acl.Rule{
        Path:            "^/admin/",
        Methods:         []string{},
        IsAuthenticated: true,
    })

    // Setup Gin router
    router := gin.Default()

    // Register middleware: ACL first, then firewall selector
    router.Use(sec.ACL.ApplyACL())
    router.Use(sec.ApplyFirewalls()) // Single middleware that selects the right firewall

    // Define routes
    router.GET("/api/public/info", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Public endpoint"})
    })

    router.GET("/api/users", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "User list"})
    })

    router.GET("/admin/settings", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Admin settings"})
    })

    router.Run(":8080")
}
```

## Request Flow

### Example 1: Public Endpoint (Single Firewall)
```
GET /api/public/info
  ↓
ACL Middleware:
  - Matches: publicRule (^/api/public)
  - Stores in context: Rule{IsAuthenticated: false}
  ↓
Firewall Middleware (auth-firewall, weight: 0):
  - Retrieves rule from context
  - Sees IsAuthenticated: false
  - Allows request to proceed
  ↓
Handler: Returns public data
```

### Example 2: Protected Endpoint (Pattern-Based Selection)
```
GET /api/users
  ↓
ACL Middleware:
  - Matches: protectedRule (^/api/users)
  - Stores in context: Rule{IsAuthenticated: true, Methods: ["GET", "POST"]}
  ↓
Firewall Selector Middleware:
  - Evaluates firewalls in weight order:
    1. admin-auth (weight: -100, pattern: "^/admin/") → no match
    2. api-auth (weight: -50, pattern: "^/api/") → matches ✓ (first match wins)
  - Selected: api-auth (first match)
  ↓
api-auth Firewall:
  - Retrieves rule from context
  - Sees IsAuthenticated: true
  - Checks authentication token
  - If not authenticated: returns 401
  - If authenticated: allows request
  ↓
Handler: Returns user data (if authenticated)
```

### Example 3: Admin Endpoint
```
GET /admin/settings
  ↓
ACL Middleware:
  - Matches: adminRule (^/admin/)
  - Stores in context: Rule{IsAuthenticated: true}
  ↓
Firewall Selector Middleware:
  - Evaluates firewalls in weight order:
    1. admin-auth (weight: -100, pattern: "^/admin/") → matches ✓ (first match wins)
  - Selected: admin-auth (first match)
  ↓
admin-auth Firewall:
  - Retrieves rule from context
  - Sees IsAuthenticated: true
  - Checks admin authentication and permissions
  - If not authorized: returns 403
  - If authorized: allows request
  ↓
Handler: Returns admin settings (if authorized)
```

### Example 4: Unmatched Path (Catch-All Fallback)
```
GET /public/info
  ↓
ACL Middleware:
  - Matches: publicRule (^/public/)
  - Stores in context: Rule{IsAuthenticated: false}
  ↓
Firewall Selector Middleware:
  - Evaluates firewalls in weight order:
    1. admin-auth (weight: -100, pattern: "^/admin/") → no match
    2. api-auth (weight: -50, pattern: "^/api/") → no match
    3. public-firewall (weight: -10, pattern: "^/public/") → matches ✓ (first match wins)
  - Selected: public-firewall (first match)
  ↓
public-firewall Firewall:
  - Retrieves rule from context
  - Sees IsAuthenticated: false
  - Allows public access
  ↓
Handler: Returns public info

GET /other/path (no specific pattern)
  ↓
ACL Middleware:
  - No matching rule
  ↓
Firewall Selector Middleware:
  - Evaluates firewalls in weight order:
    1. admin-auth (weight: -100, pattern: "^/admin/") → no match
    2. api-auth (weight: -50, pattern: "^/api/") → no match
    3. public-firewall (weight: -10, pattern: "^/public/") → no match
    4. default-firewall (weight: 0, pattern: "") → catch-all ✓
  - Selected: default-firewall (catch-all fallback)
  ↓
default-firewall Firewall:
  - Applies default security policy
  ↓
Handler: Processes request with default security
```

## Accessing the Selected Rule in Firewall

The Firewall can access the selected ACL rule like this:

```go
func (f *Firewall) ApplyFirewall() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Retrieve the selected ACL rule from context
        if ruleValue, exists := c.Get(acl.SelectedRuleKey); exists {
            if selectedRule, ok := ruleValue.(acl.Rule); ok {
                // Use the rule to make security decisions
                if selectedRule.IsAuthenticated {
                    // Implement authentication check
                    token := c.GetHeader("Authorization")
                    if token == "" {
                        c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
                        return
                    }
                    // Validate token...
                }
            }
        }
        c.Next()
    }
}
```

## Pattern Matching Guidelines

### How Pattern Matching Works

1. **Firewalls are evaluated in weight order** (lowest to highest)
2. **Each firewall's pattern is checked** against the request path
3. **First matching firewall wins** and is executed
4. **If no pattern matches**, the **first catch-all firewall** (empty pattern) is used
5. **Only one firewall runs per request**

### Pattern Best Practices

#### 1. Add High-Priority Patterns with Lower Weights

```go
// GOOD: High-priority patterns first (lower weights), catch-all last (higher weight)
sec.AddFirewallWithWeightAndPattern("admin", -100, "^/admin/")  // Highest priority
sec.AddFirewallWithWeightAndPattern("api", -50, "^/api/")       // High priority
sec.AddFirewall("default")                                       // Catch-all fallback (weight: 0)

// Result:
// - /admin/* → admin firewall (first match)
// - /api/* → api firewall (first match)
// - /other/* → default firewall (catch-all fallback)
```

#### 2. Use Weights to Control Priority

```go
// Evaluated in this order (weight ascending):
sec.AddFirewallWithWeightAndPattern("critical", -100, "^/critical/")  // Evaluated 1st (highest priority)
sec.AddFirewallWithWeightAndPattern("important", -50, "^/api/")       // Evaluated 2nd
sec.AddFirewall("default")                                             // Evaluated 3rd (catch-all)
sec.AddFirewallWithWeightAndPattern("optional", 100, "^/optional/")   // Evaluated 4th (lowest priority)

// First match wins, so lower weight = higher priority
```

#### 3. Pattern Examples

```go
// Exact match
sec.AddFirewallWithPattern("exact", "^/api/users$")  // Only /api/users

// Prefix match
sec.AddFirewallWithPattern("prefix", "^/api/")       // All /api/* paths

// Complex patterns
sec.AddFirewallWithPattern("versioned", "^/api/v[0-9]+/")  // /api/v1/, /api/v2/, etc.

// Catch-all (no pattern)
sec.AddFirewall("default")  // Matches everything
```

### Example Configuration

```go
// Add firewalls in priority order (lower weight = higher priority)
sec.AddFirewallWithWeightAndPattern("admin", -100, "^/admin/")  // Highest priority (weight: -100)
sec.AddFirewallWithWeightAndPattern("api", -50, "^/api/")       // High priority (weight: -50)
sec.AddFirewallWithWeightAndPattern("public", -10, "^/public/") // Medium priority (weight: -10)
sec.AddFirewall("default")                                       // Catch-all fallback (weight: 0)

// Request to /api/users:
// 1. admin (-100) no match
// 2. api (-50) matches ✓ (first match wins)
// Selected: api

// Request to /other/path:
// 1. admin (-100) no match
// 2. api (-50) no match
// 3. public (-10) no match
// 4. default (0) catch-all ✓
// Selected: default (catch-all fallback)
```

## Benefits

1. **Separation of Concerns**: ACL handles rule matching, Firewalls handle security enforcement
2. **Pattern-Based Selection**: Different firewalls for different paths (e.g., /api/, /admin/)
3. **First Match Wins**: Predictable firewall selection with priority-based semantics
4. **Catch-All Fallback**: Graceful handling of unmatched paths with default firewall
5. **Single Firewall Per Request**: Efficient - only one firewall executes per request
6. **Weight-Based Priority**: Control which firewall wins when multiple patterns could match
7. **Extensibility**: Easy to add new firewalls without modifying existing code
8. **Testability**: Each component can be tested independently
9. **Observable**: Firewall names, patterns, and weights are logged for debugging
10. **Reusability**: Rules can be defined once and used by multiple firewalls

