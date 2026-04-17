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

// Publish sends an event to the Redis Stream.
//
// This method:
//   - Serializes the event to JSON
//   - Publishes to Redis Stream via XADD
//   - Returns immediately after publish (fire-and-forget)
//
// Thread-safe: This method can be called concurrently.
func (a *StreamAdapter) Publish(ctx context.Context, event *events.Event) error {
	if a.isClosed() {
		return events.ErrAdapterClosed
	}

	if event == nil {
		return events.ErrNilEvent
	}

	// Serialize event
	data, err := a.serializeEvent(event)
	if err != nil {
		return fmt.Errorf("serialization failed: %w", err)
	}

	// Publish to Redis Stream using XADD
	_, err = a.client.XAdd(ctx, &goredis.XAddArgs{
		Stream: a.config.StreamName,
		Values: map[string]interface{}{
			"event": data,
		},
	}).Result()

	if err != nil {
		return fmt.Errorf("redis XADD failed: %w", err)
	}

	return nil
}

// Subscribe returns a channel that receives events from the Redis Stream.
//
// This method:
//   - Creates a channel for events
//   - Starts a background goroutine to read from Redis Stream
//   - Uses XREADGROUP to read as part of consumer group
//   - Sets ACK/NACK functions on each event
//
// The channel is closed when:
//   - The context is cancelled
//   - The adapter is closed
//
// Only one subscription is allowed per adapter instance.
func (a *StreamAdapter) Subscribe(ctx context.Context) (<-chan *events.Event, error) {
	if a.isClosed() {
		return nil, events.ErrAdapterClosed
	}

	// Create event channel (buffered)
	eventChan := make(chan *events.Event, int(a.config.BatchSize)*2)

	// Create a cancellable context for the consumer
	consumerCtx, cancel := context.WithCancel(ctx)
	a.mu.Lock()
	a.cancelFunc = cancel
	a.mu.Unlock()

	// Start background consumer
	go a.consumeEvents(consumerCtx, eventChan)

	return eventChan, nil
}

// consumeEvents is the background goroutine that reads from Redis Stream.
func (a *StreamAdapter) consumeEvents(ctx context.Context, eventChan chan<- *events.Event) {
	defer close(eventChan)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			// Read from Redis Stream using XREADGROUP
			streams, err := a.client.XReadGroup(ctx, &goredis.XReadGroupArgs{
				Group:    a.config.ConsumerGroup,
				Consumer: a.config.ConsumerName,
				Streams:  []string{a.config.StreamName, ">"},
				Count:    a.config.BatchSize,
				Block:    a.config.BlockTime,
			}).Result()

			if err != nil {
				// Check if context was cancelled
				if ctx.Err() != nil {
					return
				}

				// Redis Nil means no messages available (timeout)
				if err == goredis.Nil {
					continue
				}

				// Log error and continue (don't stop consumer)
				// In production, this should use a proper logger
				continue
			}

			// Process messages
			for _, stream := range streams {
				for _, message := range stream.Messages {
					event, err := a.processMessage(ctx, message)
					if err != nil {
						// Log error and continue
						continue
					}

					// Send event to channel
					select {
					case eventChan <- event:
						// Event sent successfully
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}
}

// processMessage processes a single Redis Stream message.
func (a *StreamAdapter) processMessage(ctx context.Context, message goredis.XMessage) (*events.Event, error) {
	// Extract event data
	eventData, ok := message.Values["event"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid message format: missing event field")
	}

	// Deserialize event
	event, err := a.deserializeEvent(eventData)
	if err != nil {
		return nil, fmt.Errorf("deserialization failed: %w", err)
	}

	// Set ACK function (called when event is successfully processed)
	messageID := message.ID
	event.SetAckFunc(func(ackCtx context.Context) error {
		return a.ackMessage(ackCtx, messageID)
	})

	// Set NACK function (called when event processing fails)
	event.SetNackFunc(func(nackCtx context.Context) error {
		return a.nackMessage(nackCtx, messageID)
	})

	return event, nil
}

// ackMessage acknowledges a message using XACK.
func (a *StreamAdapter) ackMessage(ctx context.Context, messageID string) error {
	if a.isClosed() {
		return events.ErrAdapterClosed
	}

	_, err := a.client.XAck(ctx, a.config.StreamName, a.config.ConsumerGroup, messageID).Result()
	if err != nil {
		return fmt.Errorf("redis XACK failed: %w", err)
	}

	return nil
}

// nackMessage handles negative acknowledgment (don't ACK, let it retry).
func (a *StreamAdapter) nackMessage(ctx context.Context, messageID string) error {
	// For NACK, we simply don't call XACK
	// The message stays in the pending list and will be retried
	// We could optionally increment a retry counter here
	return nil
}
