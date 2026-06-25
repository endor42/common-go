package events

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewEvent(t *testing.T) {
	payload := map[string]interface{}{
		"user_id": "usr_123",
		"email":   "test@example.com",
	}

	event := NewEvent("user.created.v1", payload)

	assert.NotEmpty(t, event.ID)
	assert.Equal(t, "user.created.v1", event.Name)
	assert.Equal(t, payload, event.Payload)
	assert.Equal(t, "v1", event.Metadata.Version)
	assert.False(t, event.Metadata.Timestamp.IsZero())
	assert.WithinDuration(t, time.Now().UTC(), event.Metadata.Timestamp, 1*time.Second)
}

func TestEvent_WithCorrelationID(t *testing.T) {
	correlationID := "cor_abc123"
	event := NewEvent("user.created.v1", nil).
		WithCorrelationID(correlationID)

	assert.Equal(t, correlationID, event.Metadata.CorrelationID)
}

func TestEvent_WithSource(t *testing.T) {
	source := "iam.users.handler"
	event := NewEvent("user.created.v1", nil).
		WithSource(source)

	assert.Equal(t, source, event.Metadata.Source)
}

func TestEvent_WithCausationID(t *testing.T) {
	causationID := "evt_parent_123"
	event := NewEvent("profile.created.v1", nil).
		WithCausationID(causationID)

	assert.Equal(t, causationID, event.Metadata.CausationID)
}

func TestEvent_GetVersion(t *testing.T) {
	tests := []struct {
		name            string
		eventName       string
		expectedVersion string
	}{
		{"v1", "user.created.v1", "v1"},
		{"v2", "user.updated.v2", "v2"},
		{"v10", "org.deleted.v10", "v10"},
		{"no version", "user.created", "v1"}, // Default to v1
		{"invalid format", "invalid", "v1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewEvent(tt.eventName, nil)
			assert.Equal(t, tt.expectedVersion, event.GetVersion())
		})
	}
}

func TestEvent_IsVersion(t *testing.T) {
	event := NewEvent("user.created.v2", nil)

	assert.True(t, event.IsVersion("v2"))
	assert.False(t, event.IsVersion("v1"))
	assert.False(t, event.IsVersion("v3"))
}

func TestEvent_GetName(t *testing.T) {
	event := NewEvent("user.created.v1", nil)
	assert.Equal(t, "user.created.v1", event.GetName())
}

func TestEvent_GetPayload(t *testing.T) {
	payload := map[string]interface{}{"foo": "bar"}
	event := NewEvent("test.v1", payload)
	assert.Equal(t, payload, event.GetPayload())
}

func TestEvent_GetMetadata(t *testing.T) {
	event := NewEvent("test.v1", nil).
		WithCorrelationID("cor_123").
		WithSource("test.service")

	metadata := event.GetMetadata()
	assert.Equal(t, "cor_123", metadata.CorrelationID)
	assert.Equal(t, "test.service", metadata.Source)
	assert.Equal(t, "v1", metadata.Version)
}

func TestEvent_AckNoop(t *testing.T) {
	event := NewEvent("test.v1", nil)

	// Should not panic with nil ackFunc
	err := event.Ack(context.Background())
	assert.NoError(t, err)
}

func TestEvent_NackNoop(t *testing.T) {
	event := NewEvent("test.v1", nil)

	// Should not panic with nil nackFunc
	err := event.Nack(context.Background())
	assert.NoError(t, err)
}

func TestEvent_AckWithFunc(t *testing.T) {
	called := false
	event := NewEvent("test.v1", nil)
	event.SetAckFunc(func(ctx context.Context) error {
		called = true
		return nil
	})

	err := event.Ack(context.Background())
	assert.NoError(t, err)
	assert.True(t, called)
}

func TestEvent_NackWithFunc(t *testing.T) {
	called := false
	event := NewEvent("test.v1", nil)
	event.SetNackFunc(func(ctx context.Context) error {
		called = true
		return nil
	})

	err := event.Nack(context.Background())
	assert.NoError(t, err)
	assert.True(t, called)
}

func TestEvent_ChainedMethods(t *testing.T) {
	event := NewEvent("user.created.v1", nil).
		WithCorrelationID("cor_123").
		WithSource("iam.handler").
		WithCausationID("evt_parent")

	assert.Equal(t, "cor_123", event.Metadata.CorrelationID)
	assert.Equal(t, "iam.handler", event.Metadata.Source)
	assert.Equal(t, "evt_parent", event.Metadata.CausationID)
}

func TestEvent_WithTags_Nil_NormalisedToEmpty(t *testing.T) {
	event := NewEvent("subject.deleted.v1", nil).
		WithTags(nil)

	assert.NotNil(t, event.Metadata.Tags)
	assert.Empty(t, event.Metadata.Tags)
}

func TestNewEvent_Tags_InitialisedEmpty(t *testing.T) {
	event := NewEvent("user.created.v1", nil)
	assert.NotNil(t, event.Metadata.Tags)
	assert.Empty(t, event.Metadata.Tags)
}

func TestEvent_WithTags(t *testing.T) {
	event := NewEvent("subject.deleted.v1", nil).
		WithTags([]string{"subject"})

	assert.Equal(t, []string{"subject"}, event.Metadata.Tags)
}

func TestEvent_WithTags_Multiple(t *testing.T) {
	event := NewEvent("subject.deleted.v1", nil).
		WithTags([]string{"subject", "rbac"})

	assert.Equal(t, []string{"subject", "rbac"}, event.Metadata.Tags)
}

func TestEvent_WithTags_Chained(t *testing.T) {
	event := NewEvent("organisation.created.v1", nil).
		WithSource("iam.organisations.model").
		WithTags([]string{"organisation"})

	assert.Equal(t, "iam.organisations.model", event.Metadata.Source)
	assert.Equal(t, []string{"organisation"}, event.Metadata.Tags)
}
