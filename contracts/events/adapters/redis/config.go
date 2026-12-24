package redis

import (
	"fmt"
	"time"
)

// StreamConfig holds configuration for Redis Stream adapter.
type StreamConfig struct {
	// StreamName is the Redis Stream key name.
	// Example: "events", "app:events"
	StreamName string

	// ConsumerGroup is the consumer group name.
	// Multiple consumers in the same group share the workload.
	// Example: "event-listeners", "app-consumers"
	ConsumerGroup string

	// ConsumerName is the unique name for this consumer instance.
	// Each listener instance should have a unique consumer name.
	// Example: "listener-1", "pod-abc-123"
	ConsumerName string

	// MaxRetries is the maximum number of retry attempts for a message.
	// A message is delivered at most MaxRetries+1 times in total (the first
	// delivery plus MaxRetries redeliveries). If it still has not been ACKed
	// after that, it is moved to the DLQ (or dropped when DLQEnabled is
	// false). The count is tracked by Redis's pending entries list delivery
	// count, so it also applies when a consumer crashes before ACK/NACK.
	// Default: 5
	MaxRetries int

	// RetryTimeout is how long to wait before retrying a pending message.
	// Messages not ACKed within this time will be retried.
	// Default: 30 seconds
	RetryTimeout time.Duration

	// ClaimMinIdleTime is the minimum idle time before claiming a pending message.
	// Messages idle longer than this can be claimed by other consumers.
	// Default: 1 minute
	ClaimMinIdleTime time.Duration

	// BlockTime is how long to block waiting for new messages.
	// This is the BLOCK parameter for XREADGROUP.
	// Default: 1 second
	BlockTime time.Duration

	// BatchSize is the number of messages to read per XREADGROUP call.
	// This is the COUNT parameter for XREADGROUP.
	// Default: 10
	BatchSize int64

	// DLQEnabled enables the Dead Letter Queue for failed messages.
	// When false, a message that exhausts its retries is ACKed and dropped
	// (counted in the events_redis_stream_dropped_total metric) instead of
	// being dead-lettered. Note that a hand-built StreamConfig has the Go
	// zero value false here; use DefaultStreamConfig to get true.
	// Default: true (via DefaultStreamConfig)
	DLQEnabled bool

	// DLQStreamName is the stream name for the Dead Letter Queue.
	// Failed messages are moved here after MaxRetries.
	// Default: {StreamName}:dlq
	DLQStreamName string
}

// Validate validates the configuration and sets defaults.
func (c *StreamConfig) Validate() error {
	if c.StreamName == "" {
		return fmt.Errorf("StreamName is required")
	}

	if c.ConsumerGroup == "" {
		return fmt.Errorf("ConsumerGroup is required")
	}

	if c.ConsumerName == "" {
		return fmt.Errorf("ConsumerName is required")
	}

	// Set defaults
	if c.MaxRetries == 0 {
		c.MaxRetries = 5
	}

	if c.RetryTimeout == 0 {
		c.RetryTimeout = 30 * time.Second
	}

	if c.ClaimMinIdleTime == 0 {
		c.ClaimMinIdleTime = 1 * time.Minute
	}

	if c.BlockTime == 0 {
		c.BlockTime = 1 * time.Second
	}

	if c.BatchSize == 0 {
		c.BatchSize = 10
	}

	if c.DLQStreamName == "" {
		c.DLQStreamName = c.StreamName + ":dlq"
	}

	// Note: DLQEnabled is a bool, so we can't check for zero value
	// The default in DefaultStreamConfig is true, but if someone
	// creates a config manually, it defaults to false (Go zero value)
	// We'll document that users should use DefaultStreamConfig or
	// explicitly set DLQEnabled if they want it enabled. With it false,
	// messages that exhaust MaxRetries are dropped (see the
	// events_redis_stream_dropped_total metric) rather than dead-lettered.

	return nil
}

// DefaultStreamConfig returns a configuration with sensible defaults.
func DefaultStreamConfig(streamName, consumerGroup, consumerName string) StreamConfig {
	return StreamConfig{
		StreamName:       streamName,
		ConsumerGroup:    consumerGroup,
		ConsumerName:     consumerName,
		MaxRetries:       5,
		RetryTimeout:     30 * time.Second,
		ClaimMinIdleTime: 1 * time.Minute,
		BlockTime:        1 * time.Second,
		BatchSize:        10,
		DLQEnabled:       true,
		DLQStreamName:    streamName + ":dlq",
	}
}
