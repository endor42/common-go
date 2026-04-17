package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/endor42/common-go/contracts/events"
	goredis "github.com/redis/go-redis/v9"
)

// StreamAdapter is a Redis Stream-based event adapter.
//
// This adapter uses Redis Streams with consumer groups for:
//   - Persistent event storage
//   - At-least-once delivery
//   - Load balancing across consumers
//   - Automatic retries via pending list
//   - Dead Letter Queue for failed messages
//
// Characteristics:
//   - Persistent (events survive restarts)
//   - ACK-based (messages must be acknowledged)
//   - Automatic retries (configurable)
//   - Consumer groups (load balancing)
//   - Dead Letter Queue support
//
// Use case: Production deployments (single region/datacenter)
type StreamAdapter struct {
	client *goredis.Client
	config StreamConfig

	mu     sync.RWMutex
	closed bool

	// cancelFunc is used to cancel the background workers
	cancelFunc context.CancelFunc
}

// NewStreamAdapter creates a new Redis Stream adapter.
//
// The adapter will:
//   - Validate configuration
//   - Create consumer group if it doesn't exist
//   - Start background workers for claiming pending messages
//
// Parameters:
//   - client: Redis client (must be connected)
//   - config: Stream configuration
//
// Returns:
//   - *StreamAdapter: The adapter instance
//   - error: Non-nil if initialization failed
func NewStreamAdapter(client *goredis.Client, config StreamConfig) (*StreamAdapter, error) {
	if client == nil {
		return nil, fmt.Errorf("redis client cannot be nil")
	}

	// Validate and set defaults
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	adapter := &StreamAdapter{
		client: client,
		config: config,
		closed: false,
	}

	// Create consumer group if it doesn't exist
	if err := adapter.ensureConsumerGroup(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ensure consumer group: %w", err)
	}

	return adapter, nil
}

// ensureConsumerGroup creates the consumer group if it doesn't exist.
func (a *StreamAdapter) ensureConsumerGroup(ctx context.Context) error {
	// Try to create the consumer group
	// If it already exists, Redis will return an error that we can ignore
	err := a.client.XGroupCreateMkStream(ctx, a.config.StreamName, a.config.ConsumerGroup, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("failed to create consumer group: %w", err)
	}

	return nil
}

// Name returns the adapter name for logging/metrics.
func (a *StreamAdapter) Name() string {
	return "redis_stream"
}

// Close cleanly shuts down the adapter.
//
// This method:
//   - Cancels background workers
//   - Marks adapter as closed
//   - Does NOT close the Redis client (caller owns it)
//
// This method is idempotent - safe to call multiple times.
func (a *StreamAdapter) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil // Already closed
	}

	a.closed = true

	// Cancel background workers if running
	if a.cancelFunc != nil {
		a.cancelFunc()
	}

	return nil
}

// serializeEvent converts an event to JSON.
func (a *StreamAdapter) serializeEvent(event *events.Event) (string, error) {
	data, err := json.Marshal(event)
	if err != nil {
		return "", fmt.Errorf("failed to marshal event: %w", err)
	}
	return string(data), nil
}

// deserializeEvent converts JSON back to an event.
func (a *StreamAdapter) deserializeEvent(data string) (*events.Event, error) {
	var event events.Event
	if err := json.Unmarshal([]byte(data), &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}
	return &event, nil
}

// isClosed checks if the adapter is closed (thread-safe).
func (a *StreamAdapter) isClosed() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.closed
}
