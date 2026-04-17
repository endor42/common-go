package events

import "context"

// Adapter defines the interface for event transport mechanisms.
// All adapters (Redis, PubSub, Memory) must implement this interface.
//
// Implementations must be thread-safe - multiple goroutines may call
// Publish() concurrently.
type Adapter interface {
	// Publish sends an event to the transport layer.
	// This method must be thread-safe.
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout control
	//   - event: The event to publish
	//
	// Returns:
	//   - error: Non-nil if publish failed
	//
	// Thread-safety: This method MUST be safe for concurrent use.
	Publish(ctx context.Context, event *Event) error

	// Subscribe returns a channel that receives events.
	// The channel is closed when the adapter is closed or context is cancelled.
	//
	// Parameters:
	//   - ctx: Context for cancellation control
	//
	// Returns:
	//   - <-chan *Event: Receive-only channel for events
	//   - error: Non-nil if subscription setup failed
	//
	// Behavior:
	//   - Returns immediately (doesn't block)
	//   - Channel closed when adapter closes or context cancelled
	//   - Calling multiple times may return error (adapter-specific)
	Subscribe(ctx context.Context) (<-chan *Event, error)

	// Close cleanly shuts down the adapter.
	// Should close all connections and channels.
	//
	// Returns:
	//   - error: Non-nil if cleanup failed
	//
	// Behavior:
	//   - Idempotent: Safe to call multiple times
	//   - Should attempt graceful shutdown
	//   - Should have internal timeout to prevent hanging
	Close() error

	// Name returns the adapter name for logging/metrics.
	//
	// Returns:
	//   - string: Adapter name (lowercase, no spaces)
	//
	// Examples: "redis_stream", "pubsub", "memory"
	Name() string
}
