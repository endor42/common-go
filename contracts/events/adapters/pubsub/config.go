package pubsub

import (
	"fmt"
	"time"
)

// PubSubConfig holds configuration for Google Cloud Pub/Sub adapter.
type PubSubConfig struct {
	// ProjectID is the Google Cloud project ID.
	// Example: "my-project-123"
	ProjectID string

	// TopicID is the Pub/Sub topic name.
	// Example: "events", "app-events"
	TopicID string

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

	if c.TopicID == "" {
		return fmt.Errorf("TopicID is required")
	}

	if c.SubscriptionID == "" {
		return fmt.Errorf("SubscriptionID is required")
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
func DefaultPubSubConfig(projectID, topicID, subscriptionID string) PubSubConfig {
	return PubSubConfig{
		ProjectID:              projectID,
		TopicID:                topicID,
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
