package events

import (
	"context"
	"fmt"
	"sync"
)

// Listener listens for events from an adapter and routes them to subscribers.
//
// The listener uses a worker pool to process events concurrently.
type Listener struct {
	adapter     Adapter
	router      *Router
	workerCount int
	eventChan   chan *Event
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

	return &Listener{
		adapter:     adapter,
		router:      NewRouter(),
		workerCount: workerCount,
		eventChan:   make(chan *Event, workerCount*2), // Buffered channel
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
//   1. Subscribes to the adapter
//   2. Starts worker pool
//   3. Feeds events from adapter to workers
//   4. Workers route events to matching subscribers
//
// Graceful shutdown:
//   - Cancel the context to stop listening
//   - All workers will finish processing current events
//   - Then the method returns
func (l *Listener) Listen(ctx context.Context) error {
	if l.adapter == nil {
		return ErrNilAdapter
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
	go func() {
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
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	// Wait for workers to finish
	wg.Wait()
	return ctx.Err()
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

			// Route event to matching subscribers
			if err := l.router.Route(event); err != nil {
				// Error already logged in router
				// Don't ACK the event (adapter will retry if supported)
				if nackErr := event.Nack(ctx); nackErr != nil {
					// Log but continue
				}
			} else {
				// Success - ACK the event
				if ackErr := event.Ack(ctx); ackErr != nil {
					// Log but continue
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
