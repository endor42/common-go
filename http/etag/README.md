# ETag Support for HTTP APIs

This package provides ETag (Entity Tag) support for HTTP APIs to enable efficient caching and conditional requests per [RFC 7232](https://tools.ietf.org/html/rfc7232).

## Overview

ETags allow clients to make conditional requests, reducing bandwidth and improving performance:

1. **Server** generates an ETag (hash) of the response
2. **Client** caches the response with its ETag
3. **Client** sends `If-None-Match: "etag-value"` on subsequent requests
4. **Server** returns `304 Not Modified` if ETag matches (no body sent)
5. **Server** returns `200 OK` with new ETag if data changed

## Features

- ✅ **MD5-based ETag generation** - Fast, low CPU overhead
- ✅ **Strong ETags** - Byte-for-byte identical responses
- ✅ **RFC 7232 compliant** - Full If-None-Match support
- ✅ **Wildcard support** - Handles `If-None-Match: *`
- ✅ **Multiple ETags** - Supports comma-separated values
- ✅ **Weak ETag comparison** - Handles W/"etag" format
- ✅ **Cache integration** - Store ETags with cached data

## Installation

```bash
go get github.com/endor42/common-go/http/etag
```

## Quick Start

### Basic Usage

```go
import "github.com/endor42/common-go/http/etag"

func GetUser(c *gin.Context) {
    user := fetchUser()
    
    // Generate ETag from response
    responseJSON, _ := json.Marshal(user)
    etagValue := etag.GenerateMD5(responseJSON)
    
    // Check If-None-Match and respond with 304 if match
    if etag.CheckAndRespond(c, etagValue) {
        return // 304 sent
    }
    
    // Return 200 with data
    c.JSON(http.StatusOK, user)
}
```

### With Cache Integration

```go
func ListPermissions(c *gin.Context) {
    // Try cache first
    var cachedResult CachedListResult
    hit, _ := cache.Get(ctx, cacheKey, &cachedResult)
    
    if hit {
        // Cache hit - check ETag from cache
        if etag.CheckAndRespond(c, cachedResult.ETag) {
            return // 304 sent - best case!
        }
        
        // ETag doesn't match - return cached data
        c.Header("ETag", cachedResult.ETag)
        c.JSON(http.StatusOK, buildResponse(cachedResult.Data))
        return
    }
    
    // Cache miss - fetch from database
    data := fetchFromDatabase()
    response := buildResponse(data)
    
    // Generate ETag
    responseJSON, _ := json.Marshal(response)
    etagValue := etag.GenerateMD5(responseJSON)
    
    // Store in cache WITH ETag
    cache.Set(ctx, cacheKey, CachedListResult{
        Data: data,
        ETag: etagValue,
    })
    
    // Return response
    c.Header("ETag", etagValue)
    c.JSON(http.StatusOK, response)
}
```

## API Reference

### GenerateMD5

Generates a strong ETag using MD5 hash.

```go
func GenerateMD5(data []byte) string
```

**Example:**
```go
responseJSON, _ := json.Marshal(response)
etag := etag.GenerateMD5(responseJSON)
// Returns: "5eb63bbbe01eeed093cb22bb8f5acdc3"
```

### Matches

Checks if If-None-Match header matches the provided ETag.

```go
func Matches(ifNoneMatch, etag string) bool
```

**Example:**
```go
ifNoneMatch := c.GetHeader("If-None-Match")
if etag.Matches(ifNoneMatch, currentETag) {
    c.Status(http.StatusNotModified)
    return
}
```

### CheckAndRespond

Convenience function that checks If-None-Match and sends 304 if matched.

```go
func CheckAndRespond(c *gin.Context, etag string) bool
```

**Returns:** `true` if 304 was sent (caller should return), `false` otherwise.

**Example:**
```go
if etag.CheckAndRespond(c, cachedETag) {
    return // 304 sent
}
// Continue with 200 response
```

### SetETag

Sets the ETag header.

```go
func SetETag(c *gin.Context, etag string)
```

**Example:**
```go
etag.SetETag(c, generatedETag)
```

## Client Examples

### cURL

```bash
# First request
curl -i http://api.example.com/v1/users
# HTTP/1.1 200 OK
# ETag: "5eb63bbbe01eeed093cb22bb8f5acdc3"

# Subsequent request with ETag
curl -i -H 'If-None-Match: "5eb63bbbe01eeed093cb22bb8f5acdc3"' \
  http://api.example.com/v1/users
# HTTP/1.1 304 Not Modified
# ETag: "5eb63bbbe01eeed093cb22bb8f5acdc3"
```

### JavaScript (Fetch API)

```javascript
// First request
const response = await fetch('/v1/users');
const etag = response.headers.get('ETag');
const data = await response.json();

// Store ETag with data
localStorage.setItem('users-etag', etag);
localStorage.setItem('users-data', JSON.stringify(data));

// Subsequent request
const cachedETag = localStorage.getItem('users-etag');
const response2 = await fetch('/v1/users', {
  headers: { 'If-None-Match': cachedETag }
});

if (response2.status === 304) {
  // Use cached data
  const data = JSON.parse(localStorage.getItem('users-data'));
} else {
  // New data
  const etag = response2.headers.get('ETag');
  const data = await response2.json();
  localStorage.setItem('users-etag', etag);
  localStorage.setItem('users-data', JSON.stringify(data));
}
```

## Performance Flow

### Request Flow with Cache + ETag Integration

```
┌─────────────────────────────────────────────────┐
│ Client Request: GET /api/resource               │
│ Header: If-None-Match: "abc123"                 │
└─────────────────────────────────────────────────┘
                    ↓
        ┌──────────────────────┐
        │ 1. Check Cache       │
        │    (Redis/Memory)    │
        └──────────────────────┘
           ↓              ↓
      Cache Hit      Cache Miss
           ↓              ↓
  ┌──────────────┐  ┌───────────────┐
  │ 2. Get       │  │ 3. Query      │
  │    Cached    │  │    Database   │
  │    Data +    │  │               │
  │    ETag      │  │               │
  └──────────────┘  └───────────────┘
       ↓                  ↓
  ┌──────────────┐  ┌───────────────┐
  │ 3. Compare   │  │ 4. Build      │
  │    Client    │  │    Response   │
  │    ETag with │  │               │
  │    Cached    │  └───────────────┘
  │    ETag      │        ↓
  └──────────────┘  ┌───────────────┐
       ↓    ↓       │ 5. Generate   │
    Match  No Match │    ETag from  │
       ↓      ↓     │    Response   │
  ┌──────┐ ┌──────┐└───────────────┘
  │ 304  │ │ 200  │      ↓
  │ Not  │ │ OK   │ ┌───────────────┐
  │ Mod. │ │+ETag │ │ 6. Store in   │
  │      │ │+Data │ │    Cache with │
  └──────┘ └──────┘ │    ETag       │
                    └───────────────┘
   ~200B    ~10KB         ↓
                    ┌──────────┐
                    │ 200 OK   │
                    │ +ETag    │
                    │ +Data    │
                    └──────────┘
                      ~10KB
```

### Performance Comparison

**Scenario 1: Cache Miss (First Request)**
```
Request → Database Query → JSON Serialization → ETag Generation → Cache Store → Network Transfer
Time: 50ms + 10ms + 1ms + 2ms + 20ms = 83ms
Bandwidth: 10KB
```

**Scenario 2: Cache Hit + ETag Mismatch (Data Changed)**
```
Request → Cache Lookup → ETag Compare → Network Transfer
Time: 5ms + 1ms + 20ms = 26ms (3x faster)
Bandwidth: 10KB
```

**Scenario 3: Cache Hit + ETag Match (Best Case)**
```
Request → Cache Lookup → ETag Compare → 304 Response
Time: 5ms + 1ms + 1ms = 7ms (12x faster)
Bandwidth: ~200 bytes (headers only - 98% reduction)
```

**Result: Up to 12x faster, 98% less bandwidth!**

## Best Practices

1. **Always generate ETags from final response** - Include all headers that affect the response
2. **Store ETags with cached data** - Avoid regenerating ETags for cache hits
3. **Use strong ETags for APIs** - Weak ETags are for HTML/CSS
4. **Set Cache-Control headers** - Combine with `Cache-Control: private, max-age=300`
5. **Handle HEAD requests** - Return ETag without body
6. **Document ETag support** - Help clients leverage caching

## Why MD5?

MD5 is used for **performance**, not security:
- ✅ Fast computation (low CPU)
- ✅ Good distribution (low collision probability)
- ✅ Shorter hashes (smaller headers)
- ❌ NOT cryptographically secure (but we don't need it to be)

For ETags, we only need to detect changes, not prevent tampering.

## License

Part of the common-go library.
