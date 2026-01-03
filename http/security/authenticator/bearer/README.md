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
5. **OnAuthenticationSuccess**: Stores the token and user in the Gin context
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

Your user implementation must provide the stored token via `GetEncodedCredentials()`:

```go
type User struct {
    Username string
    Token    string   // The stored bearer token
    Roles    []string
}

func (u *User) GetEncodedCredentials() string {
    return u.Token
}
```

## Context Values

After successful authentication, the following values are stored in the Gin context:

- `auth_token`: The `TokenInterface` containing user and credentials
- `user`: The `UserInterface` for easy access to user data

## Differences from JWT Authenticator

| Feature | BearerTokenAuthenticator | JWTTokenAuthenticator |
|---------|-------------------------|----------------------|
| Token Type | Random string | JSON Web Token |
| Validation | Direct comparison | JWT signature + claims |
| Expiration | Not handled | Checked via JWT claims |
| Use Case | Simple API keys | Stateless authentication |

## Security Notes

- Tokens are treated as opaque strings
- No expiration checking is performed (implement in UserProvider if needed)
- Tokens should be stored securely (hashed) in your database
- Use HTTPS to prevent token interception

