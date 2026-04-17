//go:build integration
// +build integration

package redis

import (
	"context"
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
	assert.GreaterOrEqual(t, len(dlqMessages), 1, "Should have at least 1 message in DLQ")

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
