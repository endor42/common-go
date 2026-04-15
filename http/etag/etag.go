package etag

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// MetricsRecorder is an optional interface for recording ETag hit/miss metrics.
// Applications can implement this to track ETag effectiveness using their
// preferred metrics system (Prometheus, StatsD, etc.).
//
// This interface allows the etag package to remain decoupled from any specific
// metrics implementation while still enabling observability.
//
// Example Prometheus implementation:
//
//	type ETagMetrics struct {
//	    hits   *prometheus.CounterVec
//	    misses *prometheus.CounterVec
//	}
//
//	func (m *ETagMetrics) RecordHit(endpoint, namespace string) {
//	    m.hits.WithLabelValues(endpoint, namespace).Inc()
//	}
//
//	func (m *ETagMetrics) RecordMiss(endpoint, namespace string) {
//	    m.misses.WithLabelValues(endpoint, namespace).Inc()
//	}
type MetricsRecorder interface {
	// RecordHit is called when an ETag matches and a 304 Not Modified is returned
	RecordHit(endpoint, namespace string)

	// RecordMiss is called when a client sends If-None-Match but the ETag doesn't match
	RecordMiss(endpoint, namespace string)
}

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

// CheckAndRespondWithMetrics is like CheckAndRespond but also records metrics.
//
// This function checks If-None-Match and sends a 304 Not Modified response if the
// ETag matches, while recording hit/miss metrics for observability.
//
// Returns true if 304 was sent (caller should return immediately).
// Returns false if no match (caller should continue with 200 response).
//
// Metrics are only recorded when:
//   - Hit: ETag matches and 304 is sent
//   - Miss: Client sent If-None-Match but ETag doesn't match
//   - Neither: Client didn't send If-None-Match (no metric recorded)
//
// Example usage in a handler:
//
//	func ListPermissions(c *gin.Context) {
//	    // ... get from cache ...
//	    if cacheHit {
//	        // Check ETag and record metrics
//	        if etag.CheckAndRespondWithMetrics(c, cachedResult.ETag, etagMetrics, "permissions:list", namespace) {
//	            return  // 304 sent - metric recorded as hit
//	        }
//	        // ETag didn't match - metric recorded as miss
//	        // Continue with 200 response...
//	    }
//	}
func CheckAndRespondWithMetrics(c *gin.Context, etag string, metrics MetricsRecorder, endpoint, namespace string) bool {
	if etag == "" {
		return false
	}

	// Always set ETag header
	c.Header("ETag", etag)

	// Check If-None-Match
	ifNoneMatch := c.GetHeader("If-None-Match")
	if ifNoneMatch == "" {
		// No If-None-Match header - don't record any metric
		return false
	}

	// If matches, send 304 and record hit
	if Matches(ifNoneMatch, etag) {
		c.Status(http.StatusNotModified)
		c.Writer.WriteHeaderNow()

		// Record hit metric
		if metrics != nil {
			metrics.RecordHit(endpoint, namespace)
		}

		return true
	}

	// ETag didn't match - record miss
	if metrics != nil {
		metrics.RecordMiss(endpoint, namespace)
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
