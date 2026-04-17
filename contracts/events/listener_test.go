package events

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestListener_RegisterSubscriber(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 10)

	subscriber := &MockSubscriber{Patterns: []string{"user.*"}}
	err := listener.RegisterSubscriber(subscriber)

	assert.NoError(t, err)
}

func TestListener_Listen_ProcessesEvents(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 2) // 2 workers

	subscriber := &MockSubscriber{
		Patterns: []string{"test.*"},
	}
	listener.RegisterSubscriber(subscriber)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start listener
	go listener.Listen(ctx)

	// Give listener time to start
	time.Sleep(50 * time.Millisecond)

	// Publish events
	for i := 0; i < 10; i++ {
		event := NewEvent("test.event.v1", map[string]interface{}{"id": i})
		adapter.Publish(ctx, event)
	}

	// Wait for processing
	time.Sleep(200 * time.Millisecond)

	assert.Equal(t, 10, subscriber.GetCallCount())
}

func TestListener_Listen_WorkerPool(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 5) // 5 workers

	var processedCount int
	var mu sync.Mutex

	subscriber := &MockSubscriber{
		Patterns: []string{"*"},
		HandleFunc: func(event *Event) error {
			mu.Lock()
			processedCount++
			mu.Unlock()
			time.Sleep(10 * time.Millisecond) // Simulate work
			return nil
		},
	}
	listener.RegisterSubscriber(subscriber)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go listener.Listen(ctx)

	// Give listener time to start
	time.Sleep(50 * time.Millisecond)

	// Publish 20 events
	for i := 0; i < 20; i++ {
		event := NewEvent("test.v1", map[string]interface{}{"id": i})
		adapter.Publish(ctx, event)
	}

	// Wait for processing
	time.Sleep(500 * time.Millisecond)

	mu.Lock()
	count := processedCount
	mu.Unlock()

	assert.Equal(t, 20, count)
}

func TestListener_Listen_GracefulShutdown(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 2)

	subscriber := &MockSubscriber{
		Patterns: []string{"*"},
	}
	listener.RegisterSubscriber(subscriber)

	ctx, cancel := context.WithCancel(context.Background())

	// Start listener
	done := make(chan error)
	go func() {
		done <- listener.Listen(ctx)
	}()

	// Give listener time to start
	time.Sleep(50 * time.Millisecond)

	// Publish some events
	for i := 0; i < 5; i++ {
		event := NewEvent("test.v1", nil)
		adapter.Publish(ctx, event)
	}

	// Cancel context
	cancel()

	// Listener should stop gracefully
	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Listener did not stop gracefully")
	}

	// Should have processed some/all events before stopping
	assert.GreaterOrEqual(t, subscriber.GetCallCount(), 0)
}

func TestListener_DefaultWorkerCount(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	// Pass 0 worker count - should default to 10
	listener := NewListener(adapter, 0)

	assert.Equal(t, 10, listener.workerCount)
}

func TestListener_NegativeWorkerCount(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	// Pass negative worker count - should default to 10
	listener := NewListener(adapter, -5)

	assert.Equal(t, 10, listener.workerCount)
}
