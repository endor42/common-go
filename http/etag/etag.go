package etag

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// GenerateMD5 generates a strong ETag using MD5 hash of the provided data.
// Returns ETag in format: "a1b2c3d4e5f6" (quoted, no W/ prefix for strong ETags)
//
// Note: MD5 is used for performance, not security. ETags are for cache validation,
// not cryptographic verification.
//
// Example:
//
//	responseJSON, _ := json.Marshal(response)
//	etag := etag.GenerateMD5(responseJSON)
//	c.Header("ETag", etag)
func GenerateMD5(data []byte) string {
	hash := md5.Sum(data)
	// Use hex encoding and wrap in quotes per RFC 7232
	return fmt.Sprintf(`"%s"`, hex.EncodeToString(hash[:]))
}

// Matches checks if the If-None-Match header value matches the provided ETag.
// Returns true if there's a match, false otherwise.
//
// Handles:
//   - Single ETag: If-None-Match: "abc123"
//   - Multiple ETags: If-None-Match: "abc123", "def456"
//   - Wildcard: If-None-Match: *
//   - Weak ETags: W/"abc123" (compares without W/ prefix)
//
// Per RFC 7232, the comparison should be case-sensitive for the quoted string.
//
// Example:
//
//	ifNoneMatch := c.GetHeader("If-None-Match")
//	if etag.Matches(ifNoneMatch, currentETag) {
//	    c.Status(http.StatusNotModified)
//	    return
//	}
func Matches(ifNoneMatch, etag string) bool {
	if ifNoneMatch == "" || etag == "" {
		return false
	}

	// Handle wildcard - matches any ETag
	if strings.TrimSpace(ifNoneMatch) == "*" {
		return true
	}

	// Normalize both ETags by removing W/ prefix for weak ETag comparison
	normalizedETag := normalizeETag(etag)

	// Split If-None-Match by comma for multiple ETags
	values := strings.Split(ifNoneMatch, ",")
	for _, value := range values {
		candidate := strings.TrimSpace(value)
		normalizedCandidate := normalizeETag(candidate)

		if normalizedCandidate == normalizedETag {
			return true
		}
	}

	return false
}

// normalizeETag removes the W/ prefix from weak ETags for comparison.
// Per RFC 7232 section 2.3.2, weak comparison should ignore the W/ prefix.
func normalizeETag(etag string) string {
	etag = strings.TrimSpace(etag)
	if strings.HasPrefix(etag, "W/") || strings.HasPrefix(etag, "w/") {
		return strings.TrimSpace(etag[2:])
	}
	return etag
}

// CheckAndRespond is a convenience function that checks If-None-Match and sends
// a 304 Not Modified response if the ETag matches.
//
// Returns true if 304 was sent (caller should return immediately).
// Returns false if no match (caller should continue with 200 response).
//
// This function also sets the ETag header regardless of match.
//
// Example:
//
//	// After retrieving cached data with ETag
//	if etag.CheckAndRespond(c, cachedResult.ETag) {
//	    return  // 304 sent
//	}
//	// Continue with 200 response...
func CheckAndRespond(c *gin.Context, etag string) bool {
	if etag == "" {
		return false
	}

	// Always set ETag header
	c.Header("ETag", etag)

	// Check If-None-Match
	ifNoneMatch := c.GetHeader("If-None-Match")
	if ifNoneMatch == "" {
		return false
	}

	// If matches, send 304
	if Matches(ifNoneMatch, etag) {
		c.Status(http.StatusNotModified)
		c.Writer.WriteHeaderNow()
		return true
	}

	return false
}

// SetETag is a convenience function that sets the ETag header.
// Use this for consistency across the codebase.
//
// Example:
//
//	etag.SetETag(c, generatedETag)
func SetETag(c *gin.Context, etag string) {
	if etag != "" {
		c.Header("ETag", etag)
	}
}
