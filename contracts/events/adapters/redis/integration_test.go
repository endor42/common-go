//go:build integration
// +build integration

package redis

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/endor42/common-go/contracts/events"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupRedis creates a Redis client and ensures Redis is running.
func setupRedis(t *testing.T) *goredis.Client {
	client := goredis.NewClient(&goredis.Options{
		Addr: "localhost:6379",
	})

	ctx := context.Background()
	err := client.Ping(ctx).Err()
	require.NoError(t, err, "Redis must be running on localhost:6379")

	return client
}

// cleanupRedis removes test streams.
func cleanupRedis(t *testing.T, client *goredis.Client, streamName string) {
	ctx := context.Background()
	client.Del(ctx, streamName)
	client.Del(ctx, streamName+":dlq")
}

// dlqLength returns the number of entries in the stream's DLQ stream.
func dlqLength(ctx context.Context, client *goredis.Client, streamName string) int64 {
	n, err := client.XLen(ctx, streamName+":dlq").Result()
	if err != nil {
		return -1
	}
	return n
}

// pendingCount returns the number of pending entries for the consumer group.
func pendingCount(ctx context.Context, client *goredis.Client, streamName, consumerGroup string) int64 {
	pending, err := client.XPending(ctx, streamName, consumerGroup).Result()
	if err != nil {
		return -1
	}
	return pending.Count
}

func TestIntegration_PublishAndSubscribe(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:events"
	defer cleanupRedis(t, client, streamName)

	ctx := context.Background()

	// Create adapter
	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	// Subscribe
	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	// Publish event
	event := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "john@example.com",
	}).WithCorrelationID("cor_abc").
		WithSource("iam.handler")

	err = adapter.Publish(ctx, event)
	require.NoError(t, err)

	// Receive event
	select {
	case received := <-eventChan:
		assert.Equal(t, event.Name, received.Name)
		assert.Equal(t, event.ID, received.ID)

		payload := received.Payload.(map[string]interface{})
		assert.Equal(t, "usr_123", payload["user_id"])
		assert.Equal(t, "john@example.com", payload["email"])

		// ACK the message
		err = received.Ack(ctx)
		assert.NoError(t, err)

	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for event from Redis")
	}
}

func TestIntegration_ConsumerGroups(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:consumer-groups"
	defer cleanupRedis(t, client, streamName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create two consumers in same group
	config1 := DefaultStreamConfig(streamName, "test-group", "consumer-1")
	adapter1, err := NewStreamAdapter(client, config1)
	require.NoError(t, err)
	defer adapter1.Close()

	config2 := DefaultStreamConfig(streamName, "test-group", "consumer-2")
	adapter2, err := NewStreamAdapter(client, config2)
	require.NoError(t, err)
	defer adapter2.Close()

	// Subscribe both
	eventChan1, _ := adapter1.Subscribe(ctx)
	eventChan2, _ := adapter2.Subscribe(ctx)

	// Publish 10 events
	for i := 0; i < 10; i++ {
		event := events.NewEvent("test.v1", map[string]interface{}{"id": i})
		err = adapter1.Publish(ctx, event)
		require.NoError(t, err)
	}

	// Collect events from both consumers
	count1 := 0
	count2 := 0
	timeout := time.After(5 * time.Second)

	for i := 0; i < 10; i++ {
		select {
		case event := <-eventChan1:
			count1++
			event.Ack(ctx)
		case event := <-eventChan2:
			count2++
			event.Ack(ctx)
		case <-timeout:
			t.Fatalf("Only received %d events", count1+count2)
		}
	}

	// Both consumers should receive some events (load balanced)
	assert.Equal(t, 10, count1+count2)
	t.Logf("Consumer 1 received: %d, Consumer 2 received: %d", count1, count2)

	// At least one consumer should have received events
	// (In practice, both should receive some, but we can't guarantee exact distribution)
	assert.True(t, count1 > 0 || count2 > 0)
}

func TestIntegration_AckAndPending(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:ack"
	defer cleanupRedis(t, client, streamName)

	ctx := context.Background()

	// Create adapter
	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	// Subscribe
	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	// Publish event
	event := events.NewEvent("test.v1", map[string]interface{}{"test": "data"})
	err = adapter.Publish(ctx, event)
	require.NoError(t, err)

	// Receive event but don't ACK
	select {
	case received := <-eventChan:
		assert.Equal(t, event.ID, received.ID)
		// Don't ACK - message should stay in pending list
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for event")
	}

	// Check pending messages
	pending, err := client.XPending(ctx, streamName, config.ConsumerGroup).Result()
	require.NoError(t, err)
	assert.Equal(t, int64(1), pending.Count, "Should have 1 pending message")
}

func TestIntegration_RetryLogic(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:retry"
	defer cleanupRedis(t, client, streamName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create adapter with short retry timeout
	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	config.RetryTimeout = 2 * time.Second
	config.ClaimMinIdleTime = 1 * time.Second
	config.MaxRetries = 3
	config.DLQEnabled = false // Disable DLQ for this test

	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	// Subscribe
	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	// Publish event
	event := events.NewEvent("test.v1", map[string]interface{}{"test": "retry"})
	err = adapter.Publish(ctx, event)
	require.NoError(t, err)

	// Receive event first time
	var firstAttempt *events.Event
	select {
	case firstAttempt = <-eventChan:
		assert.Equal(t, event.ID, firstAttempt.ID)
		// NACK (don't ACK) - should trigger retry
		err = firstAttempt.Nack(ctx)
		assert.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("Timeout waiting for first event")
	}

	// Wait for retry mechanism to kick in
	time.Sleep(3 * time.Second)

	// Should receive the event again (retry)
	select {
	case retryAttempt := <-eventChan:
		assert.Equal(t, event.ID, retryAttempt.ID)
		// ACK this time
		err = retryAttempt.Ack(ctx)
		assert.NoError(t, err)
		t.Log("Event successfully retried and ACKed")
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for retry")
	}

	// Verify no pending messages
	pending, err := client.XPending(ctx, streamName, config.ConsumerGroup).Result()
	require.NoError(t, err)
	assert.Equal(t, int64(0), pending.Count, "Should have 0 pending messages after ACK")
}

func TestIntegration_DLQ(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:dlq"
	dlqStreamName := streamName + ":dlq"
	defer cleanupRedis(t, client, streamName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create adapter with DLQ enabled
	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	config.MaxRetries = 2 // Low max retries for faster test
	config.DLQEnabled = true
	config.RetryTimeout = 1 * time.Second
	config.ClaimMinIdleTime = 500 * time.Millisecond

	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	// Subscribe
	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	// Publish event
	event := events.NewEvent("test.v1", map[string]interface{}{"test": "dlq"})
	err = adapter.Publish(ctx, event)
	require.NoError(t, err)

	// Receive and NACK multiple times to exceed max retries
	for i := 0; i < config.MaxRetries+1; i++ {
		select {
		case received := <-eventChan:
			t.Logf("Attempt %d: Received event, NACKing", i+1)
			err = received.Nack(ctx)
			assert.NoError(t, err)

			// Wait a bit for retry mechanism
			if i < config.MaxRetries {
				time.Sleep(2 * time.Second)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Timeout waiting for event attempt %d", i+1)
		}
	}

	// Give time for DLQ move to complete
	time.Sleep(1 * time.Second)

	// Check DLQ stream
	dlqMessages, err := client.XRange(ctx, dlqStreamName, "-", "+").Result()
	require.NoError(t, err)
	assert.Equal(t, 1, len(dlqMessages), "Should have exactly 1 message in DLQ")

	if len(dlqMessages) > 0 {
		t.Logf("DLQ message: %+v", dlqMessages[0].Values)
		assert.Contains(t, dlqMessages[0].Values, "event")
		assert.Contains(t, dlqMessages[0].Values, "original_stream")
	}

	// Original stream should have no pending messages
	pending, err := client.XPending(ctx, streamName, config.ConsumerGroup).Result()
	require.NoError(t, err)
	assert.Equal(t, int64(0), pending.Count, "Should have 0 pending messages (moved to DLQ)")
}

// TestIntegration_DLQ_DeliveryCount verifies an always-NACKed message is
// delivered exactly MaxRetries+1 times and then dead-lettered, for several
// MaxRetries values (regression test for issue #53, where the count never
// exceeded 1 for MaxRetries >= 2).
func TestIntegration_DLQ_DeliveryCount(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	for _, maxRetries := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("MaxRetries=%d", maxRetries), func(t *testing.T) {
			streamName := fmt.Sprintf("test:integration:dlq-count:%d", maxRetries)
			defer cleanupRedis(t, client, streamName)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
			config.MaxRetries = maxRetries
			config.RetryTimeout = 200 * time.Millisecond
			config.ClaimMinIdleTime = 100 * time.Millisecond
			config.BlockTime = 50 * time.Millisecond

			adapter, err := NewStreamAdapter(client, config)
			require.NoError(t, err)
			defer adapter.Close()

			eventChan, err := adapter.Subscribe(ctx)
			require.NoError(t, err)

			require.NoError(t, adapter.Publish(ctx, events.NewEvent("poison.v1", "x")))

			deliveries := 0
			deadLettered := false
			timeout := time.After(15 * time.Second)
			poll := time.NewTicker(50 * time.Millisecond)
			defer poll.Stop()

			for !deadLettered {
				select {
				case received := <-eventChan:
					deliveries++
					require.NoError(t, received.Nack(ctx))
				case <-poll.C:
					deadLettered = dlqLength(ctx, client, streamName) == 1
				case <-timeout:
					t.Fatalf("timed out waiting for DLQ: deliveries=%d dlq=%d",
						deliveries, dlqLength(ctx, client, streamName))
				}
			}

			// Grace period to catch any deliveries beyond dead-lettering.
			grace := time.NewTimer(500 * time.Millisecond)
			defer grace.Stop()
			graceDone := false
			for !graceDone {
				select {
				case received := <-eventChan:
					deliveries++
					_ = received.Nack(ctx)
				case <-grace.C:
					graceDone = true
				}
			}

			assert.Equal(t, maxRetries+1, deliveries,
				"message should be delivered MaxRetries+1 times before dead-lettering")
			assert.Equal(t, int64(1), dlqLength(ctx, client, streamName))
			require.Eventually(t, func() bool {
				return pendingCount(ctx, client, streamName, config.ConsumerGroup) == 0
			}, 5*time.Second, 50*time.Millisecond, "message should not remain pending after dead-lettering")
		})
	}
}

// TestIntegration_AbandonedDeadLetteredWithoutNack verifies a message whose
// consumer never ACKs or NACKs (e.g. it crashed or panicked on every
// delivery) is still bounded: delivered MaxRetries+1 times, then
// dead-lettered by the claim loop.
func TestIntegration_AbandonedDeadLetteredWithoutNack(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:dlq-abandoned"
	defer cleanupRedis(t, client, streamName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	config.MaxRetries = 2
	config.RetryTimeout = 200 * time.Millisecond
	config.ClaimMinIdleTime = 100 * time.Millisecond
	config.BlockTime = 50 * time.Millisecond

	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	require.NoError(t, adapter.Publish(ctx, events.NewEvent("poison.v1", "x")))

	deliveries := 0
	deadLettered := false
	timeout := time.After(15 * time.Second)
	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()

	for !deadLettered {
		select {
		case <-eventChan:
			deliveries++
			// Deliberately neither ACK nor NACK.
		case <-poll.C:
			deadLettered = dlqLength(ctx, client, streamName) == 1
		case <-timeout:
			t.Fatalf("timed out waiting for DLQ: deliveries=%d dlq=%d",
				deliveries, dlqLength(ctx, client, streamName))
		}
	}

	// Grace period to catch any deliveries beyond dead-lettering.
	grace := time.NewTimer(500 * time.Millisecond)
	defer grace.Stop()
	graceDone := false
	for !graceDone {
		select {
		case <-eventChan:
			deliveries++
		case <-grace.C:
			graceDone = true
		}
	}

	assert.Equal(t, config.MaxRetries+1, deliveries,
		"abandoned message should be delivered MaxRetries+1 times before dead-lettering")
	assert.Equal(t, int64(1), dlqLength(ctx, client, streamName))
	require.Eventually(t, func() bool {
		return pendingCount(ctx, client, streamName, config.ConsumerGroup) == 0
	}, 5*time.Second, 50*time.Millisecond, "message should not remain pending after dead-lettering")
}

// TestIntegration_StuckPendingDoesNotStarveOthers verifies that a full
// first page of always-failing pending messages does not prevent redelivery
// of a later, abandoned pending message (BatchSize smaller than the number
// of pending entries).
func TestIntegration_StuckPendingDoesNotStarveOthers(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:pending-starvation"
	defer cleanupRedis(t, client, streamName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	config.MaxRetries = 2
	config.RetryTimeout = 200 * time.Millisecond
	config.ClaimMinIdleTime = 100 * time.Millisecond
	config.BlockTime = 50 * time.Millisecond
	config.BatchSize = 2

	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	eventChan, err := adapter.Subscribe(ctx)
	require.NoError(t, err)

	for _, name := range []string{"poison.one.v1", "poison.two.v1", "abandoned.v1"} {
		require.NoError(t, adapter.Publish(ctx, events.NewEvent(name, "x")))
	}

	seen := map[string]int{}
	abandonedAcked := false
	finished := false
	timeout := time.After(15 * time.Second)
	poll := time.NewTicker(50 * time.Millisecond)
	defer poll.Stop()

	for !finished {
		select {
		case received := <-eventChan:
			seen[received.Name]++
			switch {
			case strings.HasPrefix(received.Name, "poison"):
				require.NoError(t, received.Nack(ctx))
			case received.Name == "abandoned.v1" && seen[received.Name] >= 2:
				require.NoError(t, received.Ack(ctx))
				abandonedAcked = true
			default:
				// First delivery of abandoned.v1: neither ACK nor NACK,
				// as if the consumer crashed after receiving it.
			}
		case <-poll.C:
			finished = abandonedAcked && dlqLength(ctx, client, streamName) == 2
		case <-timeout:
			t.Fatalf("timed out: abandonedAcked=%v seen=%v dlq=%d",
				abandonedAcked, seen, dlqLength(ctx, client, streamName))
		}
	}

	assert.True(t, abandonedAcked, "abandoned message should have been redelivered and ACKed")
	assert.Equal(t, 2, seen["abandoned.v1"])
	assert.Equal(t, 3, seen["poison.one.v1"], "poison message should drain to DLQ after MaxRetries+1 deliveries")
	assert.Equal(t, 3, seen["poison.two.v1"], "poison message should drain to DLQ after MaxRetries+1 deliveries")
	require.Eventually(t, func() bool {
		return pendingCount(ctx, client, streamName, config.ConsumerGroup) == 0
	}, 5*time.Second, 50*time.Millisecond, "no messages should remain pending")
	assert.Equal(t, int64(2), dlqLength(ctx, client, streamName))
}

// shutdownDuringClaimHook delays the first XCLAIM reply after running
// trigger (shutdown), widening the race window between the two adapter
// worker goroutines during shutdown (regression test for issue #54). The
// delay is time-based rather than waiting for channel close: with the fix
// the channel only closes after the claim worker returns, so waiting for
// close here would deadlock.
type shutdownDuringClaimHook struct {
	trigger   func()
	triggered chan struct{}
	released  chan struct{}
	delay     time.Duration
	once      sync.Once
}

func (h *shutdownDuringClaimHook) DialHook(next goredis.DialHook) goredis.DialHook {
	return next
}

func (h *shutdownDuringClaimHook) ProcessPipelineHook(next goredis.ProcessPipelineHook) goredis.ProcessPipelineHook {
	return next
}

func (h *shutdownDuringClaimHook) ProcessHook(next goredis.ProcessHook) goredis.ProcessHook {
	return func(ctx context.Context, cmd goredis.Cmder) error {
		err := next(ctx, cmd)
		if cmd.Name() == "xclaim" {
			h.once.Do(func() {
				close(h.triggered)
				h.trigger()
				time.Sleep(h.delay)
				close(h.released)
			})
		}
		return err
	}
}

// TestIntegration_ShutdownDuringPendingReclaim verifies that cancelling the
// context or calling Close while a pending message is being reclaimed does
// not panic with "send on closed channel", that the event channel is
// eventually closed, and that Close returns once the workers have exited.
func TestIntegration_ShutdownDuringPendingReclaim(t *testing.T) {
	for _, tc := range []struct {
		name         string
		closeAdapter bool
	}{
		{name: "context cancel", closeAdapter: false},
		{name: "adapter Close", closeAdapter: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := setupRedis(t)
			defer client.Close()

			streamName := fmt.Sprintf("test:integration:shutdown-reclaim:%t", tc.closeAdapter)
			defer cleanupRedis(t, client, streamName)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var adapter *StreamAdapter
			hook := &shutdownDuringClaimHook{
				triggered: make(chan struct{}),
				released:  make(chan struct{}),
				delay:     500 * time.Millisecond,
				trigger: func() {
					if tc.closeAdapter && adapter != nil {
						go adapter.Close()
					} else {
						cancel()
					}
				},
			}
			client.AddHook(hook)

			config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
			config.RetryTimeout = 200 * time.Millisecond
			config.ClaimMinIdleTime = 100 * time.Millisecond
			config.BlockTime = 50 * time.Millisecond

			var err error
			adapter, err = NewStreamAdapter(client, config)
			require.NoError(t, err)
			defer adapter.Close()

			eventChan, err := adapter.Subscribe(ctx)
			require.NoError(t, err)

			require.NoError(t, adapter.Publish(ctx, events.NewEvent("pending.v1", "x")))

			// First delivery: receive it but neither ACK nor NACK, so the
			// message stays pending and gets reclaimed by the claim worker.
			select {
			case <-eventChan:
			case <-time.After(10 * time.Second):
				t.Fatal("timed out waiting for first delivery")
			}

			// Drain the channel until it closes.
			drained := make(chan struct{})
			go func() {
				for range eventChan {
				}
				close(drained)
			}()

			// Wait until shutdown has been triggered mid-XCLAIM...
			select {
			case <-hook.triggered:
			case <-time.After(15 * time.Second):
				t.Fatal("timed out waiting for pending message reclaim")
			}

			// ...then the channel must close cleanly (no panic in the
			// worker goroutines, which would crash the test binary).
			select {
			case <-drained:
			case <-time.After(15 * time.Second):
				t.Fatal("event channel did not close after shutdown")
			}

			// Keep the test binary alive until the delayed XCLAIM reply is
			// released, so the claim worker's post-reply send attempt
			// actually executes (and would panic on the unfixed code).
			select {
			case <-hook.released:
			case <-time.After(15 * time.Second):
				t.Fatal("delayed XCLAIM reply was never released")
			}

			// Close must return promptly once workers have exited.
			closeDone := make(chan error, 1)
			go func() { closeDone <- adapter.Close() }()
			select {
			case err := <-closeDone:
				assert.NoError(t, err)
			case <-time.After(10 * time.Second):
				t.Fatal("Close did not return after shutdown completed")
			}
		})
	}
}

type slowShutdownSubscriber struct {
	started chan struct{}
	delay   time.Duration
}

func (slowShutdownSubscriber) GetSubscribedEvents() []string { return []string{"slow.v1"} }

func (s slowShutdownSubscriber) Handle(*events.Event) error {
	s.started <- struct{}{}
	time.Sleep(s.delay)
	return nil
}

// TestIntegration_ListenerAckOnShutdown reproduces issue #55 end-to-end:
// Listen is cancelled while a handler is running, the handler finishes and
// returns nil, and the message must be ACKed in Redis before Listen returns.
func TestIntegration_ListenerAckOnShutdown(t *testing.T) {
	client := setupRedis(t)
	defer client.Close()

	streamName := "test:integration:ack-on-shutdown"
	defer cleanupRedis(t, client, streamName)

	config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
	config.BlockTime = 50 * time.Millisecond
	adapter, err := NewStreamAdapter(client, config)
	require.NoError(t, err)
	defer adapter.Close()

	listener := events.NewListener(adapter, 1)
	sub := slowShutdownSubscriber{
		started: make(chan struct{}, 1),
		delay:   300 * time.Millisecond,
	}
	require.NoError(t, listener.RegisterSubscriber(sub))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- listener.Listen(ctx) }()

	require.NoError(t, adapter.Publish(context.Background(), events.NewEvent("slow.v1", "x")))

	select {
	case <-sub.started:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for handler to start")
	}

	cancel()

	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Listen to return")
	}

	pending, err := client.XPending(context.Background(), streamName, config.ConsumerGroup).Result()
	require.NoError(t, err)
	assert.Equal(t, int64(0), pending.Count, "successfully handled event must be ACKed before Listen returns")
}

type nogroupCounterHook struct {
	count atomic.Int64
}

func (h *nogroupCounterHook) DialHook(next goredis.DialHook) goredis.DialHook { return next }
func (h *nogroupCounterHook) ProcessPipelineHook(next goredis.ProcessPipelineHook) goredis.ProcessPipelineHook {
	return next
}
func (h *nogroupCounterHook) ProcessHook(next goredis.ProcessHook) goredis.ProcessHook {
	return func(ctx context.Context, cmd goredis.Cmder) error {
		err := next(ctx, cmd)
		if cmd.Name() == "xreadgroup" && isNoGroupError(err) {
			h.count.Add(1)
		}
		return err
	}
}

// TestIntegration_RecoversAfterFlushOrStreamDelete reproduces issue #59:
// after FLUSHDB or DEL stream mid-subscription, a running StreamAdapter
// recreates the consumer group from "0", delivers events published after
// the reset, and does not spin on NOGROUP errors.
func TestIntegration_RecoversAfterFlushOrStreamDelete(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reset func(ctx context.Context, client *goredis.Client, stream string) error
	}{
		{
			name: "FLUSHDB",
			reset: func(ctx context.Context, client *goredis.Client, _ string) error {
				return client.FlushDB(ctx).Err()
			},
		},
		{
			name: "DEL stream",
			reset: func(ctx context.Context, client *goredis.Client, stream string) error {
				return client.Del(ctx, stream).Err()
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := setupRedis(t)
			defer client.Close()

			counter := &nogroupCounterHook{}
			client.AddHook(counter)

			streamName := fmt.Sprintf("test:integration:reset:%s", strings.ReplaceAll(tc.name, " ", "_"))
			defer cleanupRedis(t, client, streamName)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			config := DefaultStreamConfig(streamName, "test-group", "test-consumer")
			config.BlockTime = 100 * time.Millisecond
			config.RetryTimeout = 200 * time.Millisecond
			config.ClaimMinIdleTime = 100 * time.Millisecond

			adapter, err := NewStreamAdapter(client, config)
			require.NoError(t, err)
			defer adapter.Close()

			eventChan, err := adapter.Subscribe(ctx)
			require.NoError(t, err)

			// 1. Before reset: delivery works normally.
			require.NoError(t, adapter.Publish(ctx, events.NewEvent("before.reset.v1", "1")))
			select {
			case ev := <-eventChan:
				assert.Equal(t, "before.reset.v1", ev.Name)
				require.NoError(t, ev.Ack(ctx))
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for event before reset")
			}

			// 2. Reset Redis / delete stream, then immediately publish a new event
			//    (recreates the stream key without the consumer group).
			require.NoError(t, tc.reset(ctx, client, streamName))
			require.NoError(t, adapter.Publish(ctx, events.NewEvent("after.reset.v1", "2")))

			// 3. Running subscriber must recreate the group from "0" and deliver it.
			select {
			case ev := <-eventChan:
				assert.Equal(t, "after.reset.v1", ev.Name)
				require.NoError(t, ev.Ack(ctx))
			case <-time.After(5 * time.Second):
				t.Fatalf("timed out waiting for event after %s (nogroup_errors=%d)", tc.name, counter.count.Load())
			}

			// Should not have spun on NOGROUP (at most a couple before recovery).
			assert.LessOrEqual(t, counter.count.Load(), int64(5), "consumer should recover immediately instead of spinning on NOGROUP")

			pending, err := client.XPending(ctx, streamName, config.ConsumerGroup).Result()
			require.NoError(t, err)
			assert.Equal(t, int64(0), pending.Count)
		})
	}
}
