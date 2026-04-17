package redis

import (
	"context"
	"testing"

	"github.com/endor42/common-go/contracts/events"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestNewStreamAdapter_NilClient(t *testing.T) {
	config := DefaultStreamConfig("events", "group", "consumer")

	adapter, err := NewStreamAdapter(nil, config)

	assert.Error(t, err)
	assert.Nil(t, adapter)
	assert.Contains(t, err.Error(), "redis client cannot be nil")
}

func TestNewStreamAdapter_InvalidConfig(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	config := StreamConfig{
		// Missing required fields
		StreamName: "events",
		// ConsumerGroup missing
		// ConsumerName missing
	}

	adapter, err := NewStreamAdapter(client, config)

	assert.Error(t, err)
	assert.Nil(t, adapter)
	assert.Contains(t, err.Error(), "invalid config")
}

func TestStreamAdapter_Name(t *testing.T) {
	// We can test Name() without a real Redis connection
	adapter := &StreamAdapter{}

	assert.Equal(t, "redis_stream", adapter.Name())
}

func TestStreamAdapter_Close_Idempotent(t *testing.T) {
	adapter := &StreamAdapter{
		closed: false,
	}

	// First close
	err := adapter.Close()
	assert.NoError(t, err)
	assert.True(t, adapter.closed)

	// Second close (idempotent)
	err = adapter.Close()
	assert.NoError(t, err)
	assert.True(t, adapter.closed)
}

func TestStreamAdapter_isClosed(t *testing.T) {
	adapter := &StreamAdapter{
		closed: false,
	}

	assert.False(t, adapter.isClosed())

	adapter.Close()

	assert.True(t, adapter.isClosed())
}

func TestStreamAdapter_serializeEvent(t *testing.T) {
	adapter := &StreamAdapter{}

	event := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "test@example.com",
	})

	data, err := adapter.serializeEvent(event)

	assert.NoError(t, err)
	assert.NotEmpty(t, data)
	assert.Contains(t, data, "user.created.v1")
	assert.Contains(t, data, "usr_123")
}

func TestStreamAdapter_deserializeEvent(t *testing.T) {
	adapter := &StreamAdapter{}

	originalEvent := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "test@example.com",
	})

	// Serialize
	data, err := adapter.serializeEvent(originalEvent)
	assert.NoError(t, err)

	// Deserialize
	deserializedEvent, err := adapter.deserializeEvent(data)
	assert.NoError(t, err)
	assert.Equal(t, originalEvent.ID, deserializedEvent.ID)
	assert.Equal(t, originalEvent.Name, deserializedEvent.Name)

	// Check payload
	payload := deserializedEvent.Payload.(map[string]interface{})
	assert.Equal(t, "usr_123", payload["user_id"])
	assert.Equal(t, "test@example.com", payload["email"])
}

func TestStreamAdapter_deserializeEvent_InvalidJSON(t *testing.T) {
	adapter := &StreamAdapter{}

	_, err := adapter.deserializeEvent("invalid json{")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal")
}

func TestStreamAdapter_SerializeDeserialize_Roundtrip(t *testing.T) {
	adapter := &StreamAdapter{}

	originalEvent := events.NewEvent("org.updated.v2", map[string]interface{}{
		"org_id": "org_456",
		"name":   "ACME Corp",
		"settings": map[string]interface{}{
			"feature_x": true,
			"feature_y": false,
		},
	}).WithCorrelationID("cor_123").
		WithSource("iam.organisations.handler").
		WithCausationID("evt_parent_789")

	// Serialize
	data, err := adapter.serializeEvent(originalEvent)
	assert.NoError(t, err)

	// Deserialize
	deserializedEvent, err := adapter.deserializeEvent(data)
	assert.NoError(t, err)

	// Check all fields
	assert.Equal(t, originalEvent.ID, deserializedEvent.ID)
	assert.Equal(t, originalEvent.Name, deserializedEvent.Name)
	assert.Equal(t, originalEvent.Metadata.CorrelationID, deserializedEvent.Metadata.CorrelationID)
	assert.Equal(t, originalEvent.Metadata.Source, deserializedEvent.Metadata.Source)
	assert.Equal(t, originalEvent.Metadata.CausationID, deserializedEvent.Metadata.CausationID)
	assert.Equal(t, originalEvent.Metadata.Version, deserializedEvent.Metadata.Version)

	// Check nested payload
	payload := deserializedEvent.Payload.(map[string]interface{})
	assert.Equal(t, "org_456", payload["org_id"])
	assert.Equal(t, "ACME Corp", payload["name"])

	settings := payload["settings"].(map[string]interface{})
	assert.Equal(t, true, settings["feature_x"])
	assert.Equal(t, false, settings["feature_y"])
}

func TestStreamAdapter_Publish_ClosedAdapter(t *testing.T) {
	adapter := &StreamAdapter{
		closed: true,
	}

	event := events.NewEvent("test.v1", nil)
	err := adapter.Publish(context.Background(), event)

	assert.ErrorIs(t, err, events.ErrAdapterClosed)
}

func TestStreamAdapter_Publish_NilEvent(t *testing.T) {
	adapter := &StreamAdapter{
		closed: false,
	}

	err := adapter.Publish(context.Background(), nil)

	assert.ErrorIs(t, err, events.ErrNilEvent)
}

func TestStreamAdapter_Subscribe_ClosedAdapter(t *testing.T) {
	adapter := &StreamAdapter{
		closed: true,
	}

	eventChan, err := adapter.Subscribe(context.Background())

	assert.ErrorIs(t, err, events.ErrAdapterClosed)
	assert.Nil(t, eventChan)
}

func TestStreamAdapter_processMessage_InvalidFormat(t *testing.T) {
	adapter := &StreamAdapter{}

	// Message without "event" field
	message := goredis.XMessage{
		ID: "123-0",
		Values: map[string]interface{}{
			"other": "data",
		},
	}

	event, err := adapter.processMessage(context.Background(), message)

	assert.Error(t, err)
	assert.Nil(t, event)
	assert.Contains(t, err.Error(), "invalid message format")
}

func TestStreamAdapter_processMessage_InvalidJSON(t *testing.T) {
	adapter := &StreamAdapter{}

	message := goredis.XMessage{
		ID: "123-0",
		Values: map[string]interface{}{
			"event": "invalid json{",
		},
	}

	event, err := adapter.processMessage(context.Background(), message)

	assert.Error(t, err)
	assert.Nil(t, event)
	assert.Contains(t, err.Error(), "deserialization failed")
}

func TestStreamAdapter_processMessage_Success(t *testing.T) {
	adapter := &StreamAdapter{
		config: DefaultStreamConfig("events", "group", "consumer"),
		client: goredis.NewClient(&goredis.Options{
			Addr: "localhost:6379",
		}),
	}

	originalEvent := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
	})

	// Serialize event
	data, err := adapter.serializeEvent(originalEvent)
	assert.NoError(t, err)

	// Create Redis message
	message := goredis.XMessage{
		ID: "123-0",
		Values: map[string]interface{}{
			"event": data,
		},
	}

	// Process message
	event, err := adapter.processMessage(context.Background(), message)

	assert.NoError(t, err)
	assert.NotNil(t, event)
	assert.Equal(t, originalEvent.Name, event.Name)
	assert.Equal(t, originalEvent.ID, event.ID)

	// ACK/NACK functions should be set
	// They won't actually work without real Redis, but they should not panic
	err = event.Nack(context.Background())
	assert.NoError(t, err) // NACK is a no-op
}

func TestStreamAdapter_ackMessage_ClosedAdapter(t *testing.T) {
	adapter := &StreamAdapter{
		closed: true,
	}

	err := adapter.ackMessage(context.Background(), "123-0")

	assert.ErrorIs(t, err, events.ErrAdapterClosed)
}

func TestStreamAdapter_nackMessage(t *testing.T) {
	adapter := &StreamAdapter{
		config: DefaultStreamConfig("events", "group", "consumer"),
	}

	// NACK with retry count below max - should be no-op
	err := adapter.nackMessage(context.Background(), "123-0", 2)

	assert.NoError(t, err)
}

func TestStreamAdapter_nackMessage_MaxRetriesExceeded(t *testing.T) {
	client := goredis.NewClient(&goredis.Options{
		Addr: "localhost:6379",
	})

	adapter := &StreamAdapter{
		config: StreamConfig{
			StreamName:    "test-stream",
			ConsumerGroup: "test-group",
			ConsumerName:  "test-consumer",
			MaxRetries:    5,
			DLQEnabled:    false, // Disable DLQ for this test
		},
		client: client,
	}

	// NACK with retry count >= max retries (DLQ disabled)
	// Should ACK the message to remove it
	err := adapter.nackMessage(context.Background(), "123-0", 5)

	// Will error because Redis isn't running, but that's expected
	// The important thing is the logic path is correct
	assert.Error(t, err) // Expected because no real Redis
}
