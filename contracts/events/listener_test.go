package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/endor42/common-go/contracts/events/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// Regression test for issue #55: when shutdown starts while a handler is
// running and the handler succeeds, Listener must ACK with a live context
// (not the cancelled listen context) before Listen returns.
func TestListener_Listen_AcksEventHandledDuringShutdown(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 1)

	started := make(chan struct{}, 1)
	release := make(chan struct{})
	require.NoError(t, listener.RegisterSubscriber(&MockSubscriber{
		Patterns: []string{"slow.v1"},
		HandleFunc: func(event *Event) error {
			started <- struct{}{}
			<-release
			return nil
		},
	}))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- listener.Listen(ctx)
	}()

	time.Sleep(50 * time.Millisecond)

	var (
		ackCalled      bool
		ackCtxErr      error
		ackHasDeadline bool
	)
	event := NewEvent("slow.v1", "x")
	event.SetAckFunc(func(ackCtx context.Context) error {
		ackCalled = true
		ackCtxErr = ackCtx.Err()
		_, ackHasDeadline = ackCtx.Deadline()
		return ackCtx.Err()
	})
	require.NoError(t, adapter.Publish(ctx, event))

	// Wait for handler to start, then begin shutdown mid-handler.
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()
	close(release)

	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Listener did not return after shutdown")
	}

	assert.True(t, ackCalled, "event.Ack should be called when handler succeeds during shutdown")
	assert.NoError(t, ackCtxErr, "event.Ack should receive a non-cancelled context")
	assert.True(t, ackHasDeadline, "event.Ack context should have a timeout deadline")
}

// Regression test for issue #55: same guarantee for NACK when a handler
// fails during shutdown.
func TestListener_Listen_NacksEventFailedDuringShutdown(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	listener := NewListener(adapter, 1)

	started := make(chan struct{}, 1)
	release := make(chan struct{})
	require.NoError(t, listener.RegisterSubscriber(&MockSubscriber{
		Patterns: []string{"slow.v1"},
		HandleFunc: func(event *Event) error {
			started <- struct{}{}
			<-release
			return errors.New("handler failed")
		},
	}))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- listener.Listen(ctx)
	}()

	time.Sleep(50 * time.Millisecond)

	var (
		nackCalled      bool
		nackCtxErr      error
		nackHasDeadline bool
	)
	event := NewEvent("slow.v1", "x")
	event.SetNackFunc(func(nackCtx context.Context) error {
		nackCalled = true
		nackCtxErr = nackCtx.Err()
		_, nackHasDeadline = nackCtx.Deadline()
		return nackCtx.Err()
	})
	require.NoError(t, adapter.Publish(ctx, event))

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()
	close(release)

	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Listener did not return after shutdown")
	}

	assert.True(t, nackCalled, "event.Nack should be called when handler fails during shutdown")
	assert.NoError(t, nackCtxErr, "event.Nack should receive a non-cancelled context")
	assert.True(t, nackHasDeadline, "event.Nack context should have a timeout deadline")
}

func TestListener_Listen_CountsAckAndNackFailures(t *testing.T) {
	adapter := NewMockAdapter("test")
	defer adapter.Close()

	reg := prometheus.NewRegistry()
	m := metrics.NewEventMetricsWithRegistry(reg)
	listener := NewListenerWithMetrics(adapter, 1, m)

	require.NoError(t, listener.RegisterSubscriber(&MockSubscriber{
		Patterns: []string{"ack.fail.v1"},
		HandleFunc: func(event *Event) error {
			return nil
		},
	}))
	require.NoError(t, listener.RegisterSubscriber(&MockSubscriber{
		Patterns: []string{"nack.fail.v1"},
		HandleFunc: func(event *Event) error {
			return errors.New("boom")
		},
	}))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- listener.Listen(ctx)
	}()

	time.Sleep(50 * time.Millisecond)

	ackDone := make(chan struct{}, 1)
	ev1 := NewEvent("ack.fail.v1", nil)
	ev1.SetAckFunc(func(context.Context) error {
		ackDone <- struct{}{}
		return errors.New("ack failed")
	})

	nackDone := make(chan struct{}, 1)
	ev2 := NewEvent("nack.fail.v1", nil)
	ev2.SetNackFunc(func(context.Context) error {
		nackDone <- struct{}{}
		return errors.New("nack failed")
	})

	require.NoError(t, adapter.Publish(ctx, ev1))
	require.NoError(t, adapter.Publish(ctx, ev2))

	<-ackDone
	<-nackDone
	time.Sleep(20 * time.Millisecond)
	cancel()
	<-done

	families, err := reg.Gather()
	require.NoError(t, err)

	got := map[string]float64{}
	for _, mf := range families {
		if mf.GetName() != "events_ack_failed_total" {
			continue
		}
		for _, metric := range mf.GetMetric() {
			var eventName, action string
			for _, lp := range metric.GetLabel() {
				switch lp.GetName() {
				case "event_name":
					eventName = lp.GetValue()
				case "action":
					action = lp.GetValue()
				}
			}
			got[eventName+":"+action] = metric.GetCounter().GetValue()
		}
	}

	assert.Equal(t, float64(1), got["ack.fail.v1:ack"])
	assert.Equal(t, float64(1), got["nack.fail.v1:nack"])
}
