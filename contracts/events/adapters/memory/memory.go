package memory

import (
	"context"
	"sync"

	"github.com/endor42/common-go/contracts/events"
)

// Adapter is an in-memory event adapter using Go channels.
//
// This adapter is for testing and local development only.
// Events are not persistent and will be lost if the process crashes.
//
// Characteristics:
//   - No persistence
//   - No acknowledgment (fire-and-forget)
//   - No retries
//   - Fast, zero network overhead
//
// Use case: Unit tests, local development
type Adapter struct {
	mu        sync.RWMutex
	eventChan chan *events.Event
	closed    bool
}

// NewAdapter creates a new in-memory adapter.
//
// The adapter has a buffered channel (size 100) to prevent blocking
// on publish if no subscriber is actively reading.
func NewAdapter() *Adapter {
	return &Adapter{
		eventChan: make(chan *events.Event, 100),
		closed:    false,
	}
}

// Publish sends an event to the in-memory channel.
//
// This method is thread-safe.
func (a *Adapter) Publish(ctx context.Context, event *events.Event) error {
	a.mu.RLock()
	closed := a.closed
	a.mu.RUnlock()

	if closed {
		return events.ErrAdapterClosed
	}

	select {
	case a.eventChan <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Subscribe returns a channel that receives events.
//
// Only one subscription is allowed. Calling Subscribe multiple times
// will return the same channel.
func (a *Adapter) Subscribe(ctx context.Context) (<-chan *events.Event, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.closed {
		return nil, events.ErrAdapterClosed
	}

	return a.eventChan, nil
}

// Close closes the adapter and the event channel.
//
// This method is idempotent - safe to call multiple times.
func (a *Adapter) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil // Already closed
	}

	a.closed = true
	close(a.eventChan)
	return nil
}

// Name returns the adapter name.
func (a *Adapter) Name() string {
	return "memory"
}
