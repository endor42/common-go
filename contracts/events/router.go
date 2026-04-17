package events

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/endor42/common-go/contracts/events/metrics"
)

// Router routes events to subscribers based on pattern matching.
type Router struct {
	mu          sync.RWMutex
	subscribers []Subscriber
	metrics     *metrics.EventMetrics
}

// NewRouter creates a new router.
func NewRouter() *Router {
	return &Router{
		subscribers: make([]Subscriber, 0),
		metrics:     metrics.Default(),
	}
}

// NewRouterWithMetrics creates a new router with custom metrics.
func NewRouterWithMetrics(m *metrics.EventMetrics) *Router {
	return &Router{
		subscribers: make([]Subscriber, 0),
		metrics:     m,
	}
}

// Register registers a subscriber.
func (r *Router) Register(subscriber Subscriber) error {
	if subscriber == nil {
		return ErrNilSubscriber
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.subscribers = append(r.subscribers, subscriber)
	return nil
}

// Route routes an event to all matching subscribers.
func (r *Router) Route(event *Event) error {
	if event == nil {
		return ErrNilEvent
	}

	// Record received event
	if r.metrics != nil {
		r.metrics.ReceivedTotal.WithLabelValues(event.Name).Inc()
	}

	r.mu.RLock()
	subscribers := r.subscribers
	r.mu.RUnlock()

	// Find all matching subscribers
	var lastErr error
	matchCount := 0

	for _, subscriber := range subscribers {
		patterns := subscriber.GetSubscribedEvents()
		if r.matchesAny(event.Name, patterns) {
			matchCount++

			// Measure processing time
			start := time.Now()
			err := subscriber.Handle(event)
			duration := time.Since(start)

			// Record metrics
			if r.metrics != nil {
				subscriberName := metrics.GetSubscriberName(subscriber)
				if err != nil {
					r.metrics.FailedTotal.WithLabelValues(
						event.Name,
						subscriberName,
						metrics.ClassifyError(err),
					).Inc()
					lastErr = fmt.Errorf("subscriber %T failed: %w", subscriber, err)
				} else {
					r.metrics.ProcessedTotal.WithLabelValues(
						event.Name,
						subscriberName,
					).Inc()
				}
				r.metrics.ProcessingDurationSeconds.WithLabelValues(
					event.Name,
					subscriberName,
				).Observe(duration.Seconds())
			} else if err != nil {
				lastErr = fmt.Errorf("subscriber %T failed: %w", subscriber, err)
			}
		}
	}

	return lastErr
}

// matchesAny checks if event name matches any of the patterns.
func (r *Router) matchesAny(eventName string, patterns []string) bool {
	for _, pattern := range patterns {
		if r.MatchPattern(eventName, pattern) {
			return true
		}
	}
	return false
}

// MatchPattern checks if an event name matches a pattern.
//
// Supported patterns:
//   - "user.created.v1" - Exact match
//   - "user.*" - Prefix wildcard
//   - "*.created.v1" - Suffix wildcard
//   - "*" - Match all (use sparingly)
func (r *Router) MatchPattern(eventName, pattern string) bool {
	// Exact match (including "*" catch-all)
	if pattern == eventName || pattern == "*" {
		return true
	}

	// Prefix wildcard: "user.*"
	if strings.HasSuffix(pattern, ".*") {
		prefix := strings.TrimSuffix(pattern, ".*")
		return strings.HasPrefix(eventName, prefix+".")
	}

	// Suffix wildcard: "*.created.v1"
	if strings.HasPrefix(pattern, "*.") {
		suffix := strings.TrimPrefix(pattern, "*.")
		return strings.HasSuffix(eventName, "."+suffix)
	}

	return false
}

// GetSubscribers returns all registered subscribers (for testing).
func (r *Router) GetSubscribers() []Subscriber {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy to prevent external modification
	subscribers := make([]Subscriber, len(r.subscribers))
	copy(subscribers, r.subscribers)
	return subscribers
}
