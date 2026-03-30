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

## How Authenticators Set Namespace

Different authenticators handle namespace in different ways:

### JWT Authenticator
Extracts namespace from the JWT token payload (claims). The namespace is cryptographically signed as part of the JWT, making it tamper-proof.

```go
// JWT payload includes namespace claim
{
    "sub": "user123",
    "namespace": "org-123",
    "exp": 1234567890
}

// JWT authenticator extracts and validates namespace from the signed token
```

### Bearer Token Authenticator
Retrieves namespace from the authenticated user object stored in the database/provider. The namespace is NOT extracted from client headers - it comes from server-side trusted data.

```go
// User object stored in database with namespace
type User struct {
    ID        string
    Username  string
    Token     string
    Namespace string  // Stored with the user
}

// Bearer authenticator loads user and gets namespace from user.GetNamespace()
```

### Security Note: Namespace is Server-Side

🔒 **Critical Security Principle**: The namespace is always retrieved from **server-side trusted sources**, never from client-provided data (like HTTP headers). This prevents tenant impersonation attacks.

- ✅ **JWT**: Namespace is in the signed token payload
- ✅ **Bearer**: Namespace is in the database user record
- ❌ **Client Headers**: Never trusted without validation

## Example: Complete Multi-Tenant Application

```go
package main

import (
    "github.com/endor42/common-go/http/security/authenticator"
    "github.com/endor42/common-go/http/security/authenticator/bearer"
    "github.com/endor42/common-go/http/security/firewall"
    "github.com/endor42/common-go/http/security/user"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    router := gin.Default()

    // Setup user provider with namespace support
    userProvider := user.NewInMemoryUserProvider(logger)

    // Create user with namespace (stored server-side)
    testUser := user.NewInMemoryUser("user123", "password", []string{"ROLE_USER"}, "org-123")
    userProvider.CreateUser(testUser, "org-123")

    // Setup authentication
    authManager := authenticator.NewAuthenticationManager(userProvider, logger)
    bearerAuth := bearer.NewBearerTokenAuthenticator(logger)
    authManager.AddAuthenticator(bearerAuth)

    // Setup firewall with authentication
    fw := firewall.NewFirewall(
        `^/api/`,
        firewall.NewConfig().
            SetAuthenticationManager(authManager).
            SetStateless(true),
        logger,
    )
    router.Use(fw.Handle())

    // Protected endpoint with namespace filtering
    router.GET("/api/documents", func(c *gin.Context) {
        // Get authenticated token from context
        token := c.MustGet("auth_token").(user.TokenInterface)
        namespace := token.GetNamespace()  // Retrieved from user object

        // Only return documents for this namespace
        documents := getDocumentsByNamespace(namespace)

        c.JSON(200, gin.H{
            "documents": documents,
            "namespace": namespace,
        })
    })

    router.Run(":8080")
}

func getDocumentsByNamespace(namespace string) []string {
    // Query database filtered by namespace
    // SELECT * FROM documents WHERE namespace = ?
    return []string{"doc1", "doc2"}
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

