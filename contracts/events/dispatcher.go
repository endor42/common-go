package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/endor42/common-go/contracts/events/metrics"
)

// Dispatcher dispatches events to registered adapters.
//
// The dispatcher is thread-safe and can be used concurrently
// from multiple goroutines (e.g., HTTP handlers).
type Dispatcher struct {
	mu       sync.RWMutex
	adapters []Adapter
	metrics  *metrics.EventMetrics
}

// NewDispatcher creates a new event dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		adapters: make([]Adapter, 0),
		metrics:  metrics.Default(),
	}
}

// NewDispatcherWithMetrics creates a new event dispatcher with custom metrics.
func NewDispatcherWithMetrics(m *metrics.EventMetrics) *Dispatcher {
	return &Dispatcher{
		adapters: make([]Adapter, 0),
		metrics:  m,
	}
}

// RegisterAdapter registers an adapter with the dispatcher.
//
// Adapters are called in the order they were registered.
// If an adapter fails, the dispatcher continues with the next adapter.
func (d *Dispatcher) RegisterAdapter(adapter Adapter) error {
	if adapter == nil {
		return ErrNilAdapter
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	d.adapters = append(d.adapters, adapter)
	return nil
}

// Dispatch dispatches an event to all registered adapters.
//
// This method is synchronous and blocks until all adapters have
// processed the event (or returned an error).
//
// If multiple adapters are registered and some fail, the dispatcher
// continues with remaining adapters and returns the last error encountered.
//
// Thread-safe: This method can be called concurrently from multiple goroutines.
func (d *Dispatcher) Dispatch(ctx context.Context, event *Event) error {
	if event == nil {
		return ErrNilEvent
	}

	d.mu.RLock()
	adapters := d.adapters
	d.mu.RUnlock()

	if len(adapters) == 0 {
		return ErrNoAdapters
	}

	var lastErr error
	successCount := 0

	for _, adapter := range adapters {
		// Start timer for this adapter
		start := time.Now()

		err := adapter.Publish(ctx, event)
		duration := time.Since(start)

		// Record metrics
		if d.metrics != nil {
			adapterName := metrics.FormatAdapterName(adapter.Name())
			if err != nil {
				d.metrics.DispatchFailedTotal.WithLabelValues(
					event.Name,
					adapterName,
					metrics.ClassifyError(err),
				).Inc()
			} else {
				d.metrics.DispatchedTotal.WithLabelValues(
					event.Name,
					adapterName,
				).Inc()
			}
			d.metrics.DispatchDurationSeconds.WithLabelValues(
				event.Name,
				adapterName,
			).Observe(duration.Seconds())
		}

		if err != nil {
			lastErr = fmt.Errorf("adapter %s failed: %w", adapter.Name(), err)
			// Continue to next adapter
			continue
		}
		successCount++
	}

	// If at least one adapter succeeded, consider it a success
	if successCount > 0 {
		return nil
	}

	// All adapters failed
	return lastErr
}

// GetAdapters returns all registered adapters (for testing).
func (d *Dispatcher) GetAdapters() []Adapter {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Return a copy to prevent external modification
	adapters := make([]Adapter, len(d.adapters))
	copy(adapters, d.adapters)
	return adapters
}

// Close closes all registered adapters.
//
// This method calls Close() on each adapter and returns the first error encountered.
// Even if an error occurs, it continues closing remaining adapters.
func (d *Dispatcher) Close() error {
	d.mu.RLock()
	adapters := d.adapters
	d.mu.RUnlock()

	var firstErr error
	for _, adapter := range adapters {
		if err := adapter.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}
