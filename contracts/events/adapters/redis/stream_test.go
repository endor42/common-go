package redis

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/endor42/common-go/contracts/events"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// failingRedisClient returns a Redis client whose dialer always fails, so
// tests asserting Redis errors are deterministic whether or not a real
// Redis happens to be running on localhost:6379.
func failingRedisClient() *goredis.Client {
	return goredis.NewClient(&goredis.Options{
		Addr:       "localhost:6379",
		MaxRetries: -1,
		Dialer: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return nil, errors.New("dial disabled in test")
		},
	})
}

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

	event, err := adapter.processMessage(context.Background(), message, 0)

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

	event, err := adapter.processMessage(context.Background(), message, 0)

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
	event, err := adapter.processMessage(context.Background(), message, 0)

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
	client := failingRedisClient()
	defer client.Close()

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

	// NACK with retry count >= max retries (DLQ disabled): the exhausted
	// path tries to ACK the message to drop it, which fails against the
	// unreachable Redis. The failing dialer makes this deterministic
	// whether or not a real Redis is running on localhost:6379.
	err := adapter.nackMessage(context.Background(), "123-0", 5)
	assert.Error(t, err)

	// With the DLQ enabled, the exhausted path first tries to move the
	// message to the DLQ and surfaces that error without ACKing.
	adapter.config.DLQEnabled = true
	err = adapter.nackMessage(context.Background(), "123-0", 5)
	assert.Error(t, err)
}

// Regression test for the stuck retry count (issue #53): the retry count
// used by NACK must come from the caller (the Redis pending entries list
// delivery count), not from the immutable "retry_count" stream field.
func TestStreamAdapter_processMessage_NackUsesProvidedRetryCount(t *testing.T) {
	client := failingRedisClient()
	defer client.Close()

	adapter := &StreamAdapter{
		config: StreamConfig{
			StreamName:    "test-stream",
			ConsumerGroup: "test-group",
			ConsumerName:  "test-consumer",
			MaxRetries:    5,
			DLQEnabled:    false,
		},
		client: client,
	}

	data, err := adapter.serializeEvent(events.NewEvent("test.v1", nil))
	assert.NoError(t, err)

	tests := []struct {
		name       string
		fieldValue string // value of the immutable stream-entry field
		retryCount int    // authoritative count passed to processMessage
		wantErr    bool   // whether Nack should attempt (and fail) to ACK
	}{
		{
			name:       "stream field says 99 but this is the first delivery",
			fieldValue: "99",
			retryCount: 0,
			wantErr:    false, // NACK is a no-op below MaxRetries
		},
		{
			name:       "stream field says 0 but retries are exhausted",
			fieldValue: "0",
			retryCount: 5,
			wantErr:    true, // exhausted path attempts XACK against failing dialer
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := goredis.XMessage{
				ID: "123-0",
				Values: map[string]interface{}{
					"event":       data,
					"retry_count": tt.fieldValue,
				},
			}

			event, err := adapter.processMessage(context.Background(), message, tt.retryCount)
			assert.NoError(t, err)
			assert.NotNil(t, event)

			err = event.Nack(context.Background())
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNextPendingStart(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "increments sequence", id: "1710000000000-3", want: "1710000000000-4"},
		{name: "zero id", id: "0-0", want: "0-1"},
		{name: "sequence overflow rolls into milliseconds", id: "1710000000000-281474976710655", want: "1710000000001-0"},
		{name: "missing separator", id: "123", want: ""},
		{name: "non-numeric milliseconds", id: "abc-1", want: ""},
		{name: "non-numeric sequence", id: "123-x", want: ""},
		{name: "empty", id: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, nextPendingStart(tt.id))
		})
	}
}

func TestIsNoGroupError(t *testing.T) {
	assert.False(t, isNoGroupError(nil))
	assert.False(t, isNoGroupError(errors.New("connection refused")))
	assert.True(t, isNoGroupError(errors.New("NOGROUP No such key 's' or consumer group 'g' in XREADGROUP with GROUP option")))
}

func TestNextBackoff(t *testing.T) {
	assert.Equal(t, 100*time.Millisecond, nextBackoff(0))
	assert.Equal(t, 200*time.Millisecond, nextBackoff(100*time.Millisecond))
	assert.Equal(t, 400*time.Millisecond, nextBackoff(200*time.Millisecond))
	assert.Equal(t, 800*time.Millisecond, nextBackoff(400*time.Millisecond))
	assert.Equal(t, 1*time.Second, nextBackoff(800*time.Millisecond))
	assert.Equal(t, 1*time.Second, nextBackoff(1*time.Second))
}

func TestSleepWithContext_RespectsCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	ok := sleepWithContext(ctx, 5*time.Second)
	assert.False(t, ok)
	assert.Less(t, time.Since(start), 500*time.Millisecond)
}
