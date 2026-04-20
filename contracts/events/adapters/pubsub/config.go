package pubsub

import (
	"fmt"
	"strings"
	"time"
)

// TopicStrategy defines how events are routed to topics.
type TopicStrategy string

const (
	// TopicStrategySingle routes all events to a single topic.
	// Use DefaultTopic for the topic name.
	TopicStrategySingle TopicStrategy = "single"

	// TopicStrategyDomain extracts the domain from event name and routes to domain-specific topics.
	// Example: user.created.v1 → events-user (with TopicPrefix "events-")
	TopicStrategyDomain TopicStrategy = "domain"

	// TopicStrategyCustom uses the TopicRouter function to determine the topic.
	TopicStrategyCustom TopicStrategy = "custom"
)

// TopicRouter is a function that determines which topic to use for an event.
type TopicRouter func(eventName string) string

// PubSubConfig holds configuration for Google Cloud Pub/Sub adapter.
type PubSubConfig struct {
	// ProjectID is the Google Cloud project ID.
	// Example: "my-project-123"
	ProjectID string

	// Topic Routing Configuration
	// =============================

	// TopicStrategy determines how events are routed to topics.
	// Default: TopicStrategySingle
	TopicStrategy TopicStrategy

	// DefaultTopic is the fallback topic when no route is found.
	// Required for TopicStrategySingle strategy.
	// Example: "events", "events-default"
	DefaultTopic string

	// TopicPrefix is prepended to auto-generated topic names.
	// Used with TopicStrategyDomain.
	// Example: "events-" → "events-user", "events-order"
	TopicPrefix string

	// TopicOverrides maps event name patterns to specific topics.
	// Patterns support wildcards (*).
	// Checked before strategy is applied.
	// Example: map[string]string{"audit.*.*": "events-audit", "*.critical.*": "events-critical"}
	TopicOverrides map[string]string

	// TopicRouter is a custom function to determine topic for an event.
	// Used with TopicStrategyCustom.
	// Example: func(eventName string) string { return "events-" + strings.Split(eventName, ".")[0] }
	TopicRouter TopicRouter

	// Subscription Configuration
	// ===========================

	// SubscriptionID is the Pub/Sub subscription name.
	// Example: "events-listener", "app-consumer"
	SubscriptionID string

	// MaxOutstandingMessages is the maximum number of unacknowledged messages.
	// Default: 1000
	MaxOutstandingMessages int

	// MaxOutstandingBytes is the maximum size of unacknowledged messages.
	// Default: 1GB
	MaxOutstandingBytes int

	// NumGoroutines is the number of goroutines for message processing.
	// Default: 10
	NumGoroutines int

	// AckDeadline is how long Pub/Sub waits for ACK before redelivery.
	// Default: 10 seconds
	AckDeadline time.Duration

	// MaxExtension is the maximum ack deadline extension.
	// Default: 60 minutes
	MaxExtension time.Duration

	// EnableOrdering enables message ordering within ordering keys.
	// Default: false (higher throughput)
	EnableOrdering bool

	// OrderingKey is the key used for ordered message delivery.
	// Only used if EnableOrdering is true.
	OrderingKey string

	// DeadLetterTopicID is the topic for messages that fail max delivery attempts.
	// If empty, no dead letter topic is used.
	DeadLetterTopicID string

	// MaxDeliveryAttempts is the max attempts before moving to dead letter.
	// Default: 5
	MaxDeliveryAttempts int
}

// Validate validates the configuration and sets defaults.
func (c *PubSubConfig) Validate() error {
	if c.ProjectID == "" {
		return fmt.Errorf("ProjectID is required")
	}

	if c.SubscriptionID == "" {
		return fmt.Errorf("SubscriptionID is required")
	}

	// Set topic strategy default
	if c.TopicStrategy == "" {
		c.TopicStrategy = TopicStrategySingle
	}

	// Validate strategy-specific requirements
	switch c.TopicStrategy {
	case TopicStrategySingle:
		if c.DefaultTopic == "" {
			return fmt.Errorf("DefaultTopic is required for TopicStrategySingle strategy")
		}
	case TopicStrategyDomain:
		if c.DefaultTopic == "" {
			return fmt.Errorf("DefaultTopic is required as fallback for TopicStrategyDomain")
		}
		// TopicPrefix is optional but recommended
	case TopicStrategyCustom:
		if c.TopicRouter == nil {
			return fmt.Errorf("TopicRouter function is required for TopicStrategyCustom strategy")
		}
		if c.DefaultTopic == "" {
			return fmt.Errorf("DefaultTopic is required as fallback for TopicStrategyCustom")
		}
	default:
		return fmt.Errorf("invalid TopicStrategy: %s", c.TopicStrategy)
	}

	// Set defaults
	if c.MaxOutstandingMessages == 0 {
		c.MaxOutstandingMessages = 1000
	}

	if c.MaxOutstandingBytes == 0 {
		c.MaxOutstandingBytes = 1e9 // 1GB
	}

	if c.NumGoroutines == 0 {
		c.NumGoroutines = 10
	}

	if c.AckDeadline == 0 {
		c.AckDeadline = 10 * time.Second
	}

	if c.MaxExtension == 0 {
		c.MaxExtension = 60 * time.Minute
	}

	if c.MaxDeliveryAttempts == 0 {
		c.MaxDeliveryAttempts = 5
	}

	return nil
}

// DefaultPubSubConfig returns a configuration with sensible defaults.
// Uses TopicStrategySingle - all events go to the same topic.
func DefaultPubSubConfig(projectID, defaultTopic, subscriptionID string) PubSubConfig {
	return PubSubConfig{
		ProjectID:              projectID,
		TopicStrategy:          TopicStrategySingle,
		DefaultTopic:           defaultTopic,
		SubscriptionID:         subscriptionID,
		MaxOutstandingMessages: 1000,
		MaxOutstandingBytes:    1e9, // 1GB
		NumGoroutines:          10,
		AckDeadline:            10 * time.Second,
		MaxExtension:           60 * time.Minute,
		EnableOrdering:         false,
		MaxDeliveryAttempts:    5,
	}
}

// DomainPubSubConfig returns a configuration that routes events by domain.
// Events are routed to topics based on the first part of the event name.
// Example: user.created.v1 → events-user, order.created.v1 → events-order
func DomainPubSubConfig(projectID, topicPrefix, subscriptionID string) PubSubConfig {
	return PubSubConfig{
		ProjectID:              projectID,
		TopicStrategy:          TopicStrategyDomain,
		TopicPrefix:            topicPrefix,
		DefaultTopic:           topicPrefix + "default",
		SubscriptionID:         subscriptionID,
		MaxOutstandingMessages: 1000,
		MaxOutstandingBytes:    1e9, // 1GB
		NumGoroutines:          10,
		AckDeadline:            10 * time.Second,
		MaxExtension:           60 * time.Minute,
		EnableOrdering:         false,
		MaxDeliveryAttempts:    5,
	}
}

// GetTopicForEvent determines which topic to use for an event based on the configured strategy.
func (c *PubSubConfig) GetTopicForEvent(eventName string) string {
	// 1. Check overrides first (pattern matching)
	if c.TopicOverrides != nil {
		for pattern, topic := range c.TopicOverrides {
			if matchPattern(pattern, eventName) {
				return topic
			}
		}
	}

	// 2. Apply strategy
	switch c.TopicStrategy {
	case TopicStrategySingle:
		return c.DefaultTopic

	case TopicStrategyDomain:
		domain := extractDomain(eventName)
		if domain != "" {
			return c.TopicPrefix + domain
		}
		return c.DefaultTopic

	case TopicStrategyCustom:
		if c.TopicRouter != nil {
			topic := c.TopicRouter(eventName)
			if topic != "" {
				return topic
			}
		}
		return c.DefaultTopic

	default:
		return c.DefaultTopic
	}
}

// extractDomain extracts the domain (first part) from an event name.
// Example: user.created.v1 → user
func extractDomain(eventName string) string {
	parts := strings.Split(eventName, ".")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// matchPattern checks if an event name matches a pattern with wildcard support.
// Patterns:
//   - "user.*" matches "user.created.v1", "user.updated.v1"
//   - "*.created.*" matches "user.created.v1", "order.created.v2"
//   - "*" matches everything
func matchPattern(pattern, eventName string) bool {
	if pattern == "*" {
		return true
	}

	if pattern == eventName {
		return true
	}

	patternParts := strings.Split(pattern, ".")
	eventParts := strings.Split(eventName, ".")

	if len(patternParts) != len(eventParts) {
		return false
	}

	for i, patternPart := range patternParts {
		if patternPart == "*" {
			continue
		}
		if patternPart != eventParts[i] {
			return false
		}
	}

	return true
}
