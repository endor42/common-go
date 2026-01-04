# Security Package

A comprehensive security middleware system for Gin web applications with ACL (Access Control List) and pattern-based firewall support.

## Features

- **ACL (Access Control List)**: Pattern-based request matching with voting algorithm
- **Pattern-Based Firewalls**: Each firewall can have a regex pattern to match specific paths
- **First Match Wins**: When multiple patterns match, the first one (by weight order) is selected
- **Catch-All Fallback**: If no patterns match, the first catch-all firewall (empty pattern) is used
- **Weighted Sorting**: Firewalls are evaluated in weight order (lowest to highest)
- **Single Firewall Per Request**: Only one firewall is active per request
- **Flexible Architecture**: Easy to extend and customize
- **Well-Tested**: 97%+ test coverage
- **Observable**: Comprehensive logging for debugging

## Components

### 1. ACL (Access Control List)

The ACL component matches incoming requests against defined rules and selects the best match using a voting algorithm.

**Key Features:**
- Regex-based path matching
- HTTP method filtering
- Voting algorithm for rule selection
- Context-based rule sharing

**See:** [acl/README.md](acl/README.md)

### 2. Firewall

The Firewall component enforces security policies based on ACL rules.

**Key Features:**
- Named firewalls for clarity
- Optional regex pattern matching for path-based selection
- Weight-based evaluation ordering
- First match wins when multiple patterns match
- Catch-all fallback for unmatched paths
- Only one firewall active per request
- Access to ACL rules via context

**See:** [firewall/README.md](firewall/README.md)

### 3. Security

The Security component orchestrates ACL and Firewalls.

**Key Features:**
- Manages multiple firewalls
- Automatic weight-based sorting
- Pattern-based firewall selection (first match wins)
- Catch-all fallback for unmatched requests
- Single middleware for all firewalls
- Simplified middleware registration
- Centralized security configuration

## Quick Start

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

    // Add firewalls with patterns and weights
    // Note: First match wins, so add specific patterns with lower weights first
    sec.AddFirewallWithWeightAndPattern("admin-auth", -100, "^/admin/") // Highest priority (lowest weight)
    sec.AddFirewallWithWeightAndPattern("api-auth", -50, "^/api/")      // Medium priority
    sec.AddFirewall("default")                                           // Catch-all fallback (weight: 0)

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

    // Setup router
    router := gin.Default()

    // Register middleware
    router.Use(sec.ACL.ApplyACL())
    router.Use(sec.ApplyFirewalls()) // Single middleware that selects the right firewall

    // Define routes
    router.GET("/api/public/info", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Public"})
    })

    router.GET("/api/users", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Users"})
    })

    router.Run(":8080")
}
```

## API Reference

### Security

#### `NewSecurity(logger *zap.Logger) *Security`
Creates a new Security instance with ACL and empty firewall list.

#### `RegisterFirewall(fw *firewall.Firewall)`
Registers an existing firewall instance with the Security. This allows you to create and configure a firewall before adding it to Security.

#### `AddFirewall(name string) *firewall.Firewall`
Adds a firewall with default weight (0) and no pattern (matches all paths).

#### `AddFirewallWithWeight(name string, weight int) *firewall.Firewall`
Adds a firewall with a specific weight and no pattern.

#### `AddFirewallWithPattern(name string, pattern string) (*firewall.Firewall, error)`
Adds a firewall with a regex pattern and default weight (0).

#### `AddFirewallWithWeightAndPattern(name string, weight int, pattern string) (*firewall.Firewall, error)`
Adds a firewall with both weight and pattern.

#### `GetSortedFirewalls() []*firewall.Firewall`
Returns firewalls sorted by weight (ascending).

#### `ApplyFirewalls() gin.HandlerFunc`
Returns a single middleware that selects and applies one firewall per request based on pattern matching (first match wins, with catch-all fallback).

## Pattern Matching

### How It Works

1. Firewalls are sorted by weight (lowest to highest)
2. Each firewall's pattern is checked against the request path in weight order
3. The **first matching firewall** is selected and executed
4. If no pattern matches, the **first catch-all firewall** (empty pattern) is used as fallback
5. If no firewall matches and no catch-all exists, the request proceeds without firewall

### Pattern Guidelines

- **Empty pattern (`""`)**: Matches all paths (use as catch-all/fallback)
- **Prefix match (`^/api/`)**: Matches all paths starting with `/api/`
- **Exact match (`^/api/users$`)**: Matches only `/api/users`
- **Complex patterns**: Use full regex syntax for advanced matching

### Best Practices

1. **Add high-priority patterns with lower weights** so they are evaluated first
2. **Add catch-all firewall with higher weight** to act as fallback for unmatched paths
3. **Use specific patterns for specific paths** and rely on catch-all for everything else
4. **Test patterns** to ensure they match the intended paths

## Weight Guidelines

Weights control the **evaluation order** (first match wins):

- **-1000 to -100**: Highest priority patterns (evaluated first, win if they match)
- **-99 to -50**: High-priority patterns
- **-49 to -1**: Medium-priority patterns
- **0**: Default priority
- **1 to 50**: Low-priority patterns
- **51 to 100**: Lower priority patterns
- **101+**: Catch-all patterns (evaluated last, used as fallback)

## Examples

See [EXAMPLE.md](EXAMPLE.md) for detailed examples including:
- Single firewall setup
- Multiple weighted firewalls
- Request flow diagrams
- Custom firewall implementation

## Testing

Run tests with coverage:

```bash
go test -v -cover ./http/security/...
```

Current coverage:
- Security: 97.8%
- ACL: 93.5%
- Firewall: 97.0%

## Architecture

```
Request
  ↓
ACL Middleware (matches and selects rule)
  ↓
Firewall Selector Middleware
  ├─ Evaluates firewalls in weight order (lowest to highest)
  ├─ Checks pattern match for each firewall
  ├─ Selects first matching firewall
  ├─ Falls back to first catch-all if no match
  └─ Executes selected firewall
  ↓
Handler
```

### Example Flow

Given firewalls:
- `admin-auth` (weight: -100, pattern: `^/admin/`) - matches /admin/*
- `api-auth` (weight: -50, pattern: `^/api/`) - matches /api/*
- `default` (weight: 0, pattern: `""`) - catch-all

Request to `/api/users`:
1. Evaluate `admin-auth` (weight -100) → no match
2. Evaluate `api-auth` (weight -50) → matches ✓ (first match wins)
3. **Selected**: `api-auth` (first match)

Request to `/public/info`:
1. Evaluate `admin-auth` (weight -100) → no match
2. Evaluate `api-auth` (weight -50) → no match
3. Evaluate `default` (weight 0) → catch-all ✓
4. **Selected**: `default` (catch-all fallback)

## License

See project LICENSE file.

