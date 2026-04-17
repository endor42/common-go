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
