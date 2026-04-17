package pubsub

import (
	"testing"

	"github.com/endor42/common-go/contracts/events"
	"github.com/stretchr/testify/assert"
)

func TestPubSubAdapter_Name(t *testing.T) {
	adapter := &PubSubAdapter{}
	assert.Equal(t, "pubsub", adapter.Name())
}

func TestPubSubAdapter_Close_Idempotent(t *testing.T) {
	adapter := &PubSubAdapter{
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

func TestPubSubAdapter_isClosed(t *testing.T) {
	adapter := &PubSubAdapter{
		closed: false,
	}

	assert.False(t, adapter.isClosed())

	adapter.Close()

	assert.True(t, adapter.isClosed())
}

func TestPubSubAdapter_serializeEvent(t *testing.T) {
	adapter := &PubSubAdapter{}

	event := events.NewEvent("user.created.v1", map[string]interface{}{
		"user_id": "usr_123",
		"email":   "test@example.com",
	})

	data, err := adapter.serializeEvent(event)

	assert.NoError(t, err)
	assert.NotEmpty(t, data)
	assert.Contains(t, string(data), "user.created.v1")
	assert.Contains(t, string(data), "usr_123")
}

func TestPubSubAdapter_deserializeEvent(t *testing.T) {
	adapter := &PubSubAdapter{}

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

func TestPubSubAdapter_deserializeEvent_InvalidJSON(t *testing.T) {
	adapter := &PubSubAdapter{}

	_, err := adapter.deserializeEvent([]byte("invalid json{"))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal")
}

func TestPubSubAdapter_SerializeDeserialize_Roundtrip(t *testing.T) {
	adapter := &PubSubAdapter{}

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

func TestPubSubAdapter_Publish_ClosedAdapter(t *testing.T) {
	adapter := &PubSubAdapter{
		closed: true,
	}

	event := events.NewEvent("test.v1", nil)
	err := adapter.Publish(nil, event)

	assert.ErrorIs(t, err, events.ErrAdapterClosed)
}

func TestPubSubAdapter_Publish_NilEvent(t *testing.T) {
	adapter := &PubSubAdapter{
		closed: false,
	}

	err := adapter.Publish(nil, nil)

	assert.ErrorIs(t, err, events.ErrNilEvent)
}

func TestPubSubAdapter_Subscribe_ClosedAdapter(t *testing.T) {
	adapter := &PubSubAdapter{
		closed: true,
	}

	eventChan, err := adapter.Subscribe(nil)

	assert.ErrorIs(t, err, events.ErrAdapterClosed)
	assert.Nil(t, eventChan)
}
