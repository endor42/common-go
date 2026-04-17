package events

import (
	"fmt"
	"strings"
	"sync"
)

// Router routes events to subscribers based on pattern matching.
type Router struct {
	mu          sync.RWMutex
	subscribers []Subscriber
}

// NewRouter creates a new router.
func NewRouter() *Router {
	return &Router{
		subscribers: make([]Subscriber, 0),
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
			if err := subscriber.Handle(event); err != nil {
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
