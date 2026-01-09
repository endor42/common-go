# TokenInterface Namespace Support

The `TokenInterface` now includes support for namespace/tenant context through the `GetNamespace()` method.

## Overview

The namespace represents the organizational boundary (e.g., organization ID, tenant ID) within which the user is operating. This is essential for multi-tenant applications where users belong to different organizations or tenants.

## TokenInterface

```go
type TokenInterface interface {
    // GetUser returns the authenticated user associated with this token
    GetUser() UserInterface

    // GetCredentials returns the credentials used for authentication
    // Use with caution as this may contain sensitive information
    GetCredentials() string

    // GetNamespace returns the namespace/tenant context for this token
    // This represents the organizational boundary (e.g., organization ID, tenant ID)
    // within which the user is operating
    GetNamespace() string
}
```

## Creating Tokens with Namespace

### Without Namespace (Default)

```go
token := authenticator.NewAuthenticationToken(user, credentials)
namespace := token.GetNamespace() // Returns ""
```

### With Namespace

```go
token := authenticator.NewAuthenticationTokenWithNamespace(user, credentials, "org-123")
namespace := token.GetNamespace() // Returns "org-123"
```

## Use Cases

### 1. Multi-Tenant Data Filtering

```go
func GetDocuments(c *gin.Context) {
    token := c.MustGet("token").(user.TokenInterface)
    namespace := token.GetNamespace()
    
    // Filter documents by namespace/organization
    documents := db.Query("SELECT * FROM documents WHERE org_id = ?", namespace)
    
    c.JSON(200, documents)
}
```

### 2. Authorization with Namespace Context

```go
func HasPermissionInNamespace(checker *checker.Checker, token user.TokenInterface, subject, permission string) bool {
    // Check if user has permission
    if !checker.HasPermission(subject, permission, token) {
        return false
    }
    
    // Additional namespace-specific checks
    namespace := token.GetNamespace()
    if namespace == "" {
        return false // Require namespace for this operation
    }
    
    return true
}
```

### 3. Audit Logging

```go
func LogAction(token user.TokenInterface, action string) {
    logger.Info("User action",
        zap.String("user", token.GetUser().GetUserIdentifier()),
        zap.String("namespace", token.GetNamespace()),
        zap.String("action", action))
}
```

### 4. Custom Voter with Namespace

```go
type NamespaceVoter struct {
    Logger *zap.Logger
}

func (v *NamespaceVoter) HasPermission(subject string, permission string, token user.TokenInterface) bool {
    if token == nil || token.GetUser() == nil {
        return false
    }
    
    namespace := token.GetNamespace()
    if namespace == "" {
        // Deny access if no namespace is set
        return false
    }
    
    // Check if user has permission in this specific namespace
    // This could involve checking a database or external service
    return checkNamespacePermission(namespace, token.GetUser(), subject, permission)
}
```

## Best Practices

1. **Always validate namespace**: Check if namespace is empty when it's required
2. **Use for data isolation**: Filter all queries by namespace to ensure tenant isolation
3. **Include in audit logs**: Always log namespace for security and compliance
4. **Validate namespace access**: Ensure users can only access their assigned namespace(s)
5. **Consider namespace hierarchy**: Some systems may have nested namespaces (org > team > project)

## Migration Guide

If you have existing code using `TokenInterface`, you need to:

1. **Update custom token implementations** to include `GetNamespace()` method:
   ```go
   type MyCustomToken struct {
       User      user.UserInterface
       Namespace string
   }
   
   func (t *MyCustomToken) GetNamespace() string {
       return t.Namespace
   }
   ```

2. **Update mock tokens in tests** to include `GetNamespace()` method:
   ```go
   type MockToken struct {
       User      user.UserInterface
       Namespace string
   }
   
   func (m *MockToken) GetNamespace() string {
       return m.Namespace
   }
   ```

3. **Optionally use namespace** in your application logic where multi-tenancy is needed

## Example: Complete Multi-Tenant Application

```go
package main

import (
    "github.com/endor42/common-go/http/security/authenticator"
    "github.com/endor42/common-go/http/security/user"
    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()
    
    // Authentication middleware that sets namespace
    router.Use(func(c *gin.Context) {
        // ... authentication logic ...
        
        // Extract namespace from JWT claims, header, or database
        namespace := extractNamespaceFromRequest(c)
        
        // Create token with namespace
        token := authenticator.NewAuthenticationTokenWithNamespace(
            authenticatedUser,
            credentials,
            namespace,
        )
        
        c.Set("token", token)
        c.Next()
    })
    
    // Protected endpoint with namespace filtering
    router.GET("/documents", func(c *gin.Context) {
        token := c.MustGet("token").(user.TokenInterface)
        namespace := token.GetNamespace()
        
        // Only return documents for this namespace
        documents := getDocumentsByNamespace(namespace)
        
        c.JSON(200, gin.H{
            "documents": documents,
            "namespace": namespace,
        })
    })
    
    router.Run(":8080")
}
```

## Naming Rationale

We chose `GetNamespace()` over alternatives because:

- ✅ **Clear and unambiguous**: No confusion with Go's `context.Context`
- ✅ **Industry standard**: Commonly used in Kubernetes, cloud platforms
- ✅ **Flexible**: Can represent org, team, project, tenant, etc.
- ✅ **Widely understood**: Familiar term in multi-tenant systems

Alternative names considered:
- ❌ `GetContext()` - Confusing with `context.Context`
- ❌ `GetOrganisation()` - Too specific, assumes organizational structure
- ⚠️ `GetTenant()` - Good alternative, but less flexible

