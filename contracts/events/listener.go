package events

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/endor42/common-go/contracts/events/metrics"
	"github.com/google/uuid"
)

// defaultAckTimeout bounds ACK/NACK calls so they can still complete when
// the listener context is cancelled while a handler is in flight.
const defaultAckTimeout = 5 * time.Second

// Listener listens for events from an adapter and routes them to subscribers.
//
// The listener uses a worker pool to process events concurrently.
type Listener struct {
	adapter     Adapter
	router      *Router
	workerCount int
	eventChan   chan *Event
	metrics     *metrics.EventMetrics
	listenerID  string // Unique ID for this listener instance
}

// NewListener creates a new event listener with a worker pool.
//
// Parameters:
//   - adapter: The adapter to receive events from
//   - workerCount: Number of concurrent workers (default: 10)
//
// The worker count determines how many events can be processed concurrently.
// For I/O-bound subscribers (email, HTTP), use 2-5x CPU cores.
// For CPU-bound subscribers, use CPU cores count.
func NewListener(adapter Adapter, workerCount int) *Listener {
	if workerCount <= 0 {
		workerCount = 10 // Default
	}

	m := metrics.Default()
	router := NewRouterWithMetrics(m)

	return &Listener{
		adapter:     adapter,
		router:      router,
		workerCount: workerCount,
		eventChan:   make(chan *Event, workerCount*2), // Buffered channel
		metrics:     m,
		listenerID:  uuid.NewString(),
	}
}

// NewListenerWithMetrics creates a new event listener with custom metrics.
func NewListenerWithMetrics(adapter Adapter, workerCount int, m *metrics.EventMetrics) *Listener {
	if workerCount <= 0 {
		workerCount = 10 // Default
	}

	router := NewRouterWithMetrics(m)

	return &Listener{
		adapter:     adapter,
		router:      router,
		workerCount: workerCount,
		eventChan:   make(chan *Event, workerCount*2),
		metrics:     m,
		listenerID:  uuid.NewString(),
	}
}

// RegisterSubscriber registers a subscriber with the listener.
func (l *Listener) RegisterSubscriber(subscriber Subscriber) error {
	return l.router.Register(subscriber)
}

// Listen starts listening for events and processing them with the worker pool.
//
// This method blocks until the context is cancelled or an error occurs.
//
// The listener:
//  1. Subscribes to the adapter
//  2. Starts worker pool
//  3. Feeds events from adapter to workers
//  4. Workers route events to matching subscribers
//
// Graceful shutdown:
//   - Cancel the context to stop listening
//   - All workers will finish processing current events
//   - Then the method returns
func (l *Listener) Listen(ctx context.Context) error {
	if l.adapter == nil {
		return ErrNilAdapter
	}

	// Set initial worker count metric
	if l.metrics != nil {
		l.metrics.ListenerWorkersActive.WithLabelValues(l.listenerID).Set(float64(l.workerCount))
		// Set to 0 when done
		defer l.metrics.ListenerWorkersActive.WithLabelValues(l.listenerID).Set(0)
	}

	// Subscribe to adapter
	adapterEvents, err := l.adapter.Subscribe(ctx)
	if err != nil {
		return fmt.Errorf("failed to subscribe to adapter: %w", err)
	}

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < l.workerCount; i++ {
		wg.Add(1)
		go l.worker(ctx, &wg, i)
	}

	// Feed events to workers
	go l.feedEvents(ctx, adapterEvents)

	// Wait for workers to finish
	wg.Wait()
	return ctx.Err()
}

// feedEvents feeds events from adapter to workers and tracks queue depth.
func (l *Listener) feedEvents(ctx context.Context, adapterEvents <-chan *Event) {
	defer close(l.eventChan)

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-adapterEvents:
			if !ok {
				// Adapter channel closed
				return
			}

			select {
			case l.eventChan <- event:
				// Event queued for processing
				// Update queue depth metric
				if l.metrics != nil {
					l.metrics.ListenerQueueDepth.WithLabelValues(l.listenerID).Set(float64(len(l.eventChan)))
				}
			case <-ctx.Done():
				return
			}
		}
	}
}

// worker processes events from the event channel.
func (l *Listener) worker(ctx context.Context, wg *sync.WaitGroup, workerID int) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-l.eventChan:
			if !ok {
				// Event channel closed
				return
			}

			// Update queue depth after dequeuing
			if l.metrics != nil {
				l.metrics.ListenerQueueDepth.WithLabelValues(l.listenerID).Set(float64(len(l.eventChan)))
			}

			// Route event to matching subscribers
			// (Routing metrics are tracked in router.Route())
			//
			// Use a detached context with a short timeout for ACK/NACK so
			// in-flight handlers that finish during shutdown can still
			// acknowledge or negatively acknowledge the event.
			if err := l.router.Route(event); err != nil {
				// Error already logged in router
				// Don't ACK the event (adapter will retry if supported)
				nackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultAckTimeout)
				nackErr := event.Nack(nackCtx)
				cancel()
				if nackErr != nil {
					log.Printf("events: failed to NACK event %s (id=%s): %v", event.Name, event.ID, nackErr)
					if l.metrics != nil && l.metrics.AckFailedTotal != nil {
						l.metrics.AckFailedTotal.WithLabelValues(event.Name, "nack").Inc()
					}
				}
			} else {
				// Success - ACK the event
				ackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultAckTimeout)
				ackErr := event.Ack(ackCtx)
				cancel()
				if ackErr != nil {
					log.Printf("events: failed to ACK event %s (id=%s): %v", event.Name, event.ID, ackErr)
					if l.metrics != nil && l.metrics.AckFailedTotal != nil {
						l.metrics.AckFailedTotal.WithLabelValues(event.Name, "ack").Inc()
					}
				}
			}
		}
	}
}

// Stop gracefully stops the listener (helper for context cancellation).
func (l *Listener) Stop() error {
	// The actual stopping is done via context cancellation
	// This method is here for API completeness
	return nil
}
