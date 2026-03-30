# Bearer Token Authenticator

This package provides a Bearer token authenticator for the Endor42 security framework.

## Overview

The `BearerTokenAuthenticator` implements the `Authenticator` interface for Bearer token authentication. It treats tokens as random strings (not JWTs) and validates them through direct comparison.

## Usage

```go
package main

import (
    "github.com/endor42/common-go/http/security/authenticator"
    "github.com/endor42/common-go/http/security/authenticator/bearer"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    
    // Create a bearer token authenticator
    bearerAuth := bearer.NewBearerTokenAuthenticator(logger)
    
    // Add it to your authentication manager
    authManager := authenticator.NewAuthenticationManager(userProvider, logger)
    authManager.AddAuthenticator(bearerAuth)
}
```

## Authentication Flow

1. **Supports**: Checks if the request contains `Authorization: Bearer <token>` header
2. **GetCredentials**: Extracts the token from the header (without "Bearer " prefix)
3. **GetUser**: Loads the user by the token using the UserProvider
4. **CheckCredentials**: Compares the provided token with the user's stored token
5. **OnAuthenticationSuccess**: Retrieves namespace from the user object and stores token with namespace in the Gin context
6. **OnAuthenticationFailure**: Returns 401 Unauthorized response

## Token Format

Expected header format:
```
Authorization: Bearer <random-string-token>
```

Example:
```
Authorization: Bearer abc123xyz789
```

## User Implementation

Your user implementation must provide:
1. The stored token via `GetEncodedCredentials()`
2. The namespace via `GetNamespace()` (for multi-tenant applications)

```go
type User struct {
    Username  string
    Token     string   // The stored bearer token
    Namespace string   // The tenant/organization ID
    Roles     []string
}

func (u *User) GetEncodedCredentials() string {
    return u.Token
}

func (u *User) GetNamespace() string {
    return u.Namespace
}
```

**Note**: The namespace is retrieved from the user object stored in your database/provider, NOT from client HTTP headers. This prevents tenant impersonation attacks.

## Context Values

After successful authentication, the following values are stored in the Gin context:

- `auth_token`: The `TokenInterface` containing user, credentials, and namespace (retrieved from user object)
- `user`: The `UserInterface` for easy access to user data

Example:
```go
func MyHandler(c *gin.Context) {
    // Get the authentication token with namespace
    token := c.MustGet("auth_token").(user.TokenInterface)

    // Access user and namespace
    user := token.GetUser()
    namespace := token.GetNamespace()  // From user.GetNamespace(), not from HTTP headers

    // Use namespace for multi-tenant data filtering
    documents := db.Query("SELECT * FROM documents WHERE namespace = ?", namespace)

    c.JSON(200, documents)
}
```

## Differences from JWT Authenticator

| Feature | BearerTokenAuthenticator | JWTTokenAuthenticator |
|---------|-------------------------|----------------------|
| Token Type | Random string | JSON Web Token |
| Validation | Direct comparison | JWT signature + claims |
| Namespace Source | User object (DB) | JWT claims (signed) |
| Expiration | Not handled | Checked via JWT claims |
| Use Case | Simple API keys | Stateless authentication |

## Multi-Tenancy Support

The authenticator automatically retrieves the namespace from the user object using `GetNamespace()`:

```go
// After authentication succeeds
user := userProvider.LoadUserByUsername(token)
namespace := user.GetNamespace()  // Retrieved from database

// Namespace is stored in the auth_token context
token := &AuthenticationToken{
    User:        user,
    Credentials: credentials,
    Namespace:   namespace,  // Server-side trusted data
}
```

**Security Note**: The namespace is NEVER read from client-provided HTTP headers (like `X-Tenant-ID`). It always comes from the server-side user object stored in your database/provider. This prevents tenant impersonation attacks where a client could claim to belong to a different tenant.

## Security Notes

- Tokens are treated as opaque strings
- No expiration checking is performed (implement in UserProvider if needed)
- Tokens should be stored securely (hashed) in your database
- Use HTTPS to prevent token interception
- **Namespace security**: Namespace is retrieved from server-side user data, never from client headers

