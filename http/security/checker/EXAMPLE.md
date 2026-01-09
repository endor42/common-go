# Checker and Voter Example

This example demonstrates how to use the `Checker` with `Voter` implementations for permission-based authorization.

## Overview

The `Checker` is responsible for checking permissions using multiple voters. Each voter implements the `VoterInterface` and makes authorization decisions based on subject, permission, and user token.

## Basic Usage

```go
package main

import (
    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/voter"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    
    // Create security instance (includes Checker)
    sec := security.NewSecurity(logger)
    
    // Create and add a RoleVoter
    roleVoter := voter.NewRoleVoter(logger)
    sec.Checker.AddVoter(roleVoter)
    
    // Now you can check permissions
    // (assuming you have a token from authentication)
    hasPermission := sec.Checker.HasPermission("document", "read", token)
    if hasPermission {
        // User has permission to read documents
    }
}
```

## Using RoleVoter

The `RoleVoter` checks permissions based on user roles using the naming convention:
`ROLE_<SUBJECT>_<PERMISSION>`

### Example Roles

- `ROLE_ADMIN` - Has all permissions (admin override)
- `ROLE_DOCUMENT_READ` - Can read documents
- `ROLE_DOCUMENT_CREATE` - Can create documents
- `ROLE_USER_DELETE` - Can delete users
- `ROLE_PERMISSION_UPDATE` - Can update permissions

### Example

```go
// Create a RoleVoter
roleVoter := voter.NewRoleVoter(logger)
sec.Checker.AddVoter(roleVoter)

// Check if user can read documents
// This checks for ROLE_ADMIN or ROLE_DOCUMENT_READ
canRead := sec.Checker.HasPermission("document", "read", token)

// Check if user can create users
// This checks for ROLE_ADMIN or ROLE_USER_CREATE
canCreate := sec.Checker.HasPermission("user", "create", token)
```

## Custom Admin Role

You can customize the admin role name:

```go
// Use ROLE_SUPERADMIN instead of ROLE_ADMIN
roleVoter := voter.NewRoleVoterWithAdminRole("ROLE_SUPERADMIN", logger)
sec.Checker.AddVoter(roleVoter)
```

## Multiple Voters

The Checker supports multiple voters using an **affirmative strategy** - if ANY voter grants permission, access is allowed:

```go
// Add multiple voters
roleVoter := voter.NewRoleVoter(logger)
customVoter := NewMyCustomVoter(logger)

sec.Checker.AddVoter(roleVoter)
sec.Checker.AddVoter(customVoter)

// Permission is granted if either voter approves
hasPermission := sec.Checker.HasPermission("document", "read", token)
```

## Creating Custom Voters

You can create custom voters by implementing the `VoterInterface`:

```go
package myapp

import (
    "github.com/endor42/common-go/http/security/user"
    "go.uber.org/zap"
)

type MyCustomVoter struct {
    Logger *zap.Logger
}

func NewMyCustomVoter(logger *zap.Logger) *MyCustomVoter {
    return &MyCustomVoter{Logger: logger}
}

func (v *MyCustomVoter) HasPermission(subject string, permission string, token user.TokenInterface) bool {
    // Implement your custom authorization logic here
    // For example, check database, external service, etc.
    
    if token == nil || token.GetUser() == nil {
        return false
    }
    
    user := token.GetUser()
    
    // Example: Allow all read operations for enabled users
    if permission == "read" && user.IsEnabled() {
        return true
    }
    
    return false
}
```

## Integration with Gin Middleware

### Method 1: Using DenyAccessUnlessGranted (Recommended)

The `DenyAccessUnlessGranted` method is a convenience method that automatically handles token retrieval, permission checking, and error responses:

```go
package main

import (
    "net/http"

    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/voter"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    sec := security.NewSecurity(logger)

    // Add RoleVoter
    roleVoter := voter.NewRoleVoter(logger)
    sec.Checker.AddVoter(roleVoter)

    router := gin.Default()

    // Example endpoint with permission check using DenyAccessUnlessGranted
    router.GET("/documents", func(c *gin.Context) {
        // Check permission - automatically handles token retrieval and error responses
        if !sec.Checker.DenyAccessUnlessGranted(c, "document", "read") {
            return // 403 Forbidden already sent
        }

        // User has permission, proceed with request
        c.JSON(http.StatusOK, gin.H{
            "documents": []string{"doc1", "doc2"},
        })
    })

    router.Run(":8080")
}
```

**Benefits of DenyAccessUnlessGranted:**
- ✅ Automatically retrieves `auth_token` from Gin context
- ✅ Handles token validation and type checking
- ✅ Sends standardized 403 Forbidden responses
- ✅ Includes comprehensive logging with user and namespace
- ✅ Clean, one-line authorization check

### Method 2: Manual Permission Check

For more control, you can manually check permissions:

```go
package main

import (
    "net/http"

    "github.com/endor42/common-go/http/security"
    "github.com/endor42/common-go/http/security/user"
    "github.com/endor42/common-go/http/security/voter"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    sec := security.NewSecurity(logger)

    // Add RoleVoter
    roleVoter := voter.NewRoleVoter(logger)
    sec.Checker.AddVoter(roleVoter)

    router := gin.Default()

    // Example endpoint with manual permission check
    router.GET("/documents", func(c *gin.Context) {
        // Get token from context (set by authentication middleware)
        tokenValue, exists := c.Get("auth_token")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
            return
        }

        token := tokenValue.(user.TokenInterface)

        // Check permission
        if !sec.Checker.HasPermission("document", "read", token) {
            c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
            return
        }

        // User has permission, proceed with request
        // You can also access the namespace for multi-tenant filtering
        namespace := token.GetNamespace()
        c.JSON(http.StatusOK, gin.H{
            "documents": []string{"doc1", "doc2"},
            "namespace": namespace,
        })
    })

    router.Run(":8080")
}
```

## Using Namespace for Multi-Tenancy

The `TokenInterface` includes a `GetNamespace()` method that returns the namespace/tenant context:

```go
// Create a token with namespace
token := authenticator.NewAuthenticationTokenWithNamespace(user, credentials, "org-123")

// Access namespace in your code
namespace := token.GetNamespace() // Returns "org-123"

// Use namespace for filtering data by organization/tenant
documents := db.GetDocuments(namespace)
```

This is useful for:
- Multi-tenant applications where users belong to organizations
- Filtering data by organization/tenant
- Enforcing data isolation between tenants
- Audit logging with organizational context

## Permission Naming Convention

For consistency, use the following naming convention:

- **Subject**: The resource being accessed (lowercase: `document`, `user`, `permission`)
- **Permission**: The action being performed (lowercase: `read`, `create`, `update`, `delete`)
- **Role**: The role format (uppercase: `ROLE_<SUBJECT>_<PERMISSION>`)

### Examples

| Subject | Permission | Role |
|---------|-----------|------|
| document | read | ROLE_DOCUMENT_READ |
| document | create | ROLE_DOCUMENT_CREATE |
| user | update | ROLE_USER_UPDATE |
| user | delete | ROLE_USER_DELETE |
| permission | read | ROLE_PERMISSION_READ |

