# ACL and Firewall Integration Example

This document demonstrates how the ACL (Access Control List) and Firewall middleware work together.

## How It Works

1. **ACL Middleware** runs first and:
   - Matches incoming requests against defined rules
   - Selects the best matching rule using the Vote algorithm
   - Stores the selected rule in the Gin context using `acl.SelectedRuleKey`

2. **Firewall Middleware** runs second and:
   - Retrieves the selected ACL rule from the context
   - Makes security decisions based on the rule properties (e.g., `IsAuthenticated`)
   - Implements authentication/authorization logic

## Code Example

```go
package main

import (
    "github.com/endor42/common-go/http/security/acl"
    "github.com/endor42/common-go/http/security/firewall"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    
    // Create ACL and Firewall
    aclInstance := acl.NewAccessControl(logger)
    firewallInstance := firewall.NewFirewall(logger)
    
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
    aclInstance.AddRule(publicRule)
    aclInstance.AddRule(protectedRule)
    aclInstance.AddRule(adminRule)
    
    // Setup Gin router
    router := gin.Default()
    
    // Register middleware in order: ACL first, then Firewall
    router.Use(aclInstance.ApplyACL())
    router.Use(firewallInstance.ApplyFirewall())
    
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

## Request Flow

### Example 1: Public Endpoint
```
GET /api/public/info
  ↓
ACL Middleware:
  - Matches: publicRule (^/api/public)
  - Stores in context: Rule{IsAuthenticated: false}
  ↓
Firewall Middleware:
  - Retrieves rule from context
  - Sees IsAuthenticated: false
  - Allows request to proceed
  ↓
Handler: Returns public data
```

### Example 2: Protected Endpoint
```
GET /api/users
  ↓
ACL Middleware:
  - Matches: protectedRule (^/api/users)
  - Stores in context: Rule{IsAuthenticated: true, Methods: ["GET", "POST"]}
  ↓
Firewall Middleware:
  - Retrieves rule from context
  - Sees IsAuthenticated: true
  - Checks authentication (TODO: implement)
  - If authenticated: allows request
  - If not authenticated: returns 401
  ↓
Handler: Returns user data (if authenticated)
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

## Benefits

1. **Separation of Concerns**: ACL handles rule matching, Firewall handles security enforcement
2. **Flexibility**: Rules can be defined once and used by multiple middleware
3. **Extensibility**: Easy to add more middleware that uses the selected rule
4. **Testability**: Each component can be tested independently

