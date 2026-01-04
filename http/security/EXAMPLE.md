# Complete Security Framework Example

This example demonstrates how to use the complete security framework with ACL, Firewall, and Authentication.

## Overview

The security framework consists of three main components:

1. **ACL (Access Control List)** - Defines which paths require authentication
2. **Firewall** - Enforces authentication based on ACL rules
3. **Authentication Manager** - Handles the authentication process using various strategies

## How It Works

1. **ACL Middleware** runs first and:
   - Matches incoming requests against defined rules
   - Selects the best matching rule using the Vote algorithm
   - Stores the selected rule in the Gin context using `acl.SelectedRuleKey`

2. **Firewall Middleware** runs second and:
   - **First checks `Firewall.Security`**:
     - If `Security = false` → Skip all authentication (for public assets, etc.)
     - If `Security = true` (default) → Continue to ACL rule check
   - **Then checks ACL rule** (if Security is enabled):
     - If `IsAuthenticated = false` → Skip authentication (manual override)
     - If `IsAuthenticated = true` (default) → Perform authentication
   - Calls `AuthenticationManager.Authenticate()` if authentication is required
   - Returns 401 if authentication fails
   - Stores authenticated user in context if successful
   - Continues to handler if authentication succeeds or is not required

## Complete Example with Authentication

```go
package main

import (
	"github.com/endor42/common-go/http/security"
	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/authenticator"
	"github.com/endor42/common-go/http/security/authenticator/bearer"
	"github.com/endor42/common-go/http/security/firewall"
	"github.com/endor42/common-go/http/security/user"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Step 1: Create User Provider and add users
	userProvider := user.NewInMemoryUserProvider()
	userProvider.CreateUser("admin", "admin-token-123", []string{"ROLE_ADMIN"}, true)
	userProvider.CreateUser("user", "user-token-456", []string{"ROLE_USER"}, true)

	// Step 2: Create Authentication Manager
	authManager := authenticator.NewAuthenticationManager(userProvider, logger)
	authManager.AddAuthenticator(bearer.NewBearerTokenAuthenticator(logger))

	// Step 3: Create ACL and define rules
	aclInstance := acl.NewAccessControl(logger)

	// Public endpoints (no authentication required)
	aclInstance.AddRule(acl.Rule{
		Path:            "^/api/public",
		Methods:         []string{"GET"},
		IsAuthenticated: false,
	})

	// Protected endpoints (authentication required)
	aclInstance.AddRule(acl.Rule{
		Path:            "^/api/users",
		Methods:         []string{"GET", "POST"},
		IsAuthenticated: true,
	})

	aclInstance.AddRule(acl.Rule{
		Path:            "^/api/admin",
		Methods:         []string{"GET", "POST", "PUT", "DELETE"},
		IsAuthenticated: true,
	})

	// Step 4: Create Firewall and set authentication manager
	apiFirewall := firewall.NewFirewall("api-firewall", logger)
	apiFirewall.SetAuthenticationManager(authManager)

	// Step 5: Create Security instance and add firewall
	sec := security.NewSecurity(logger)
	sec.AddFirewall(apiFirewall)

	// Step 6: Set up Gin router
	router := gin.Default()

	// Apply security middleware (ACL first, then Firewall)
	router.Use(aclInstance.ApplyACL())
	router.Use(sec.ApplyFirewalls())

	// Define routes
	router.GET("/api/public", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Public endpoint - no authentication required"})
	})

	router.GET("/api/users", func(c *gin.Context) {
		// Get authenticated user from context
		userValue, _ := c.Get("user")
		authenticatedUser := userValue.(user.UserInterface)

		c.JSON(200, gin.H{
			"message": "Protected endpoint",
			"user":    authenticatedUser.GetUserIdentifier(),
			"roles":   authenticatedUser.GetRoles(),
		})
	})

	router.POST("/api/admin", func(c *gin.Context) {
		userValue, _ := c.Get("user")
		authenticatedUser := userValue.(user.UserInterface)

		c.JSON(200, gin.H{
			"message": "Admin endpoint",
			"user":    authenticatedUser.GetUserIdentifier(),
		})
	})

	// Start server
	router.Run(":8080")
}
```

## Testing the API

### Public Endpoint (No Authentication)

```bash
curl http://localhost:8080/api/public
# Response: {"message":"Public endpoint - no authentication required"}
```

### Protected Endpoint (With Authentication)

```bash
# Success
curl -H "Authorization: Bearer user-token-456" http://localhost:8080/api/users
# Response: {"message":"Protected endpoint","roles":["ROLE_USER"],"user":"user"}

# Failure (no token)
curl http://localhost:8080/api/users
# Response: 401 Unauthorized

# Failure (invalid token)
curl -H "Authorization: Bearer invalid-token" http://localhost:8080/api/users
# Response: 401 Unauthorized
```

### Admin Endpoint

```bash
curl -X POST -H "Authorization: Bearer admin-token-123" http://localhost:8080/api/admin
# Response: {"message":"Admin endpoint","user":"admin"}
```

## Advanced Configuration

### Disabling Security for Public Paths

You can disable security entirely for specific path patterns (e.g., `/public/**`, `/assets/**`) by setting `Security = false` on the firewall:

```go
package main

import (
	"github.com/endor42/common-go/http/security/firewall"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()

	// Create firewall for public assets with security disabled
	publicFirewall, _ := firewall.NewFirewallWithWeightAndPattern(
		"public-firewall",
		-100, // High priority
		"^/public/",
		logger,
	)
	publicFirewall.SetSecurity(false) // Disable all security checks

	// Create firewall for static assets with security disabled
	assetsFirewall, _ := firewall.NewFirewallWithWeightAndPattern(
		"assets-firewall",
		-90,
		"^/assets/",
		logger,
	)
	assetsFirewall.SetSecurity(false) // Disable all security checks

	// Create firewall for API with security enabled (default)
	apiFirewall, _ := firewall.NewFirewallWithPattern("api-firewall", "^/api/", logger)
	// apiFirewall.SetAuthenticationManager(authManager) // Set auth manager for protected routes

	// Setup Gin router
	router := gin.Default()

	// Apply firewalls
	router.Use(publicFirewall.ApplyFirewall())
	router.Use(assetsFirewall.ApplyFirewall())
	router.Use(apiFirewall.ApplyFirewall())

	// Define routes
	router.GET("/public/info", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Public - no security checks"})
	})

	router.GET("/assets/logo.png", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Asset - no security checks"})
	})

	router.GET("/api/users", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API - security checks applied"})
	})

	router.Run(":8080")
}
```

**Security Control Levels:**

1. **Firewall.Security = false** → Skip all authentication (for `/public/**`, `/assets/**`)
2. **Firewall.Security = true** (default) + **ACLRule.IsAuthenticated = false** → Skip authentication (manual override)
3. **Firewall.Security = true** (default) + **ACLRule.IsAuthenticated = true** (default) → Perform authentication

### Multiple Firewalls with Patterns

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

### Using RegisterFirewall for Custom Configuration

If you need to create and configure a firewall before adding it to Security, use `RegisterFirewall`:

```go
package main

import (
    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/authenticator"
    "github.com/endor42/common-go/http/security/firewall"
    "github.com/endor42/common-go/http/security/user"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()

    // Create user provider and authentication manager
    userProvider := user.NewInMemoryUserProvider()
    userProvider.CreateUser("admin", "admin-token", []string{"ROLE_ADMIN"}, true)

    authManager := authenticator.NewAuthenticationManager(logger)
    // Add authenticators to authManager...

    // Create Security instance
    sec := security.NewSecurity(logger)

    // Create and configure a firewall manually
    apiFirewall, _ := firewall.NewFirewallWithWeightAndPattern("api-firewall", -50, "^/api/", logger)
    apiFirewall.SetAuthenticationManager(authManager)
    apiFirewall.SetSecurity(true)

    // Register the pre-configured firewall
    sec.RegisterFirewall(apiFirewall)

    // You can also mix RegisterFirewall with Add methods
    sec.AddFirewall("default-firewall") // Creates and adds in one step

    // Setup Gin router
    router := gin.Default()
    router.Use(sec.ApplyFirewalls())

    router.GET("/api/users", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "User list"})
    })

    router.Run(":8080")
}
```

**When to use `RegisterFirewall`:**
- When you need to configure a firewall before adding it to Security
- When you want to reuse a firewall instance across multiple Security instances
- When you need to set up complex firewall configurations (authentication manager, custom settings, etc.)

**When to use `AddFirewall*` methods:**
- When you want to create and add a firewall in one step
- For simple firewall configurations
- When you don't need to reference the firewall before adding it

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

