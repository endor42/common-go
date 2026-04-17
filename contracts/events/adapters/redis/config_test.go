package redis

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStreamConfig_Validate_Required(t *testing.T) {
	tests := []struct {
		name      string
		config    StreamConfig
		wantError bool
		errorMsg  string
	}{
		{
			name:      "missing stream name",
			config:    StreamConfig{ConsumerGroup: "group", ConsumerName: "consumer"},
			wantError: true,
			errorMsg:  "StreamName is required",
		},
		{
			name:      "missing consumer group",
			config:    StreamConfig{StreamName: "events", ConsumerName: "consumer"},
			wantError: true,
			errorMsg:  "ConsumerGroup is required",
		},
		{
			name:      "missing consumer name",
			config:    StreamConfig{StreamName: "events", ConsumerGroup: "group"},
			wantError: true,
			errorMsg:  "ConsumerName is required",
		},
		{
			name: "all required fields present",
			config: StreamConfig{
				StreamName:    "events",
				ConsumerGroup: "group",
				ConsumerName:  "consumer",
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestStreamConfig_Validate_Defaults(t *testing.T) {
	config := StreamConfig{
		StreamName:    "events",
		ConsumerGroup: "group",
		ConsumerName:  "consumer",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Check defaults
	assert.Equal(t, 5, config.MaxRetries)
	assert.Equal(t, 30*time.Second, config.RetryTimeout)
	assert.Equal(t, 1*time.Minute, config.ClaimMinIdleTime)
	assert.Equal(t, 1*time.Second, config.BlockTime)
	assert.Equal(t, int64(10), config.BatchSize)
	assert.Equal(t, "events:dlq", config.DLQStreamName)

	// DLQEnabled defaults to false (Go zero value) when manually creating config
	// Use DefaultStreamConfig() to get DLQEnabled=true by default
	assert.False(t, config.DLQEnabled)
}

func TestStreamConfig_Validate_CustomValues(t *testing.T) {
	config := StreamConfig{
		StreamName:       "custom-events",
		ConsumerGroup:    "custom-group",
		ConsumerName:     "custom-consumer",
		MaxRetries:       3,
		RetryTimeout:     10 * time.Second,
		ClaimMinIdleTime: 30 * time.Second,
		BlockTime:        2 * time.Second,
		BatchSize:        20,
		DLQEnabled:       false,
		DLQStreamName:    "custom-dlq",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Custom values should be preserved
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 10*time.Second, config.RetryTimeout)
	assert.Equal(t, 30*time.Second, config.ClaimMinIdleTime)
	assert.Equal(t, 2*time.Second, config.BlockTime)
	assert.Equal(t, int64(20), config.BatchSize)
	assert.Equal(t, "custom-dlq", config.DLQStreamName)
	assert.False(t, config.DLQEnabled)
}

func TestDefaultStreamConfig(t *testing.T) {
	config := DefaultStreamConfig("events", "group", "consumer")

	assert.Equal(t, "events", config.StreamName)
	assert.Equal(t, "group", config.ConsumerGroup)
	assert.Equal(t, "consumer", config.ConsumerName)
	assert.Equal(t, 5, config.MaxRetries)
	assert.Equal(t, 30*time.Second, config.RetryTimeout)
	assert.Equal(t, 1*time.Minute, config.ClaimMinIdleTime)
	assert.Equal(t, 1*time.Second, config.BlockTime)
	assert.Equal(t, int64(10), config.BatchSize)
	assert.True(t, config.DLQEnabled)
	assert.Equal(t, "events:dlq", config.DLQStreamName)

	// Should be valid without calling Validate()
	err := config.Validate()
	assert.NoError(t, err)
}

func TestStreamConfig_DLQStreamName_Default(t *testing.T) {
	config := StreamConfig{
		StreamName:    "my-stream",
		ConsumerGroup: "group",
		ConsumerName:  "consumer",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// DLQ stream name should default to {StreamName}:dlq
	assert.Equal(t, "my-stream:dlq", config.DLQStreamName)
}

func TestStreamConfig_DLQStreamName_Custom(t *testing.T) {
	config := StreamConfig{
		StreamName:    "my-stream",
		ConsumerGroup: "group",
		ConsumerName:  "consumer",
		DLQStreamName: "custom-dlq-stream",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Custom DLQ stream name should be preserved
	assert.Equal(t, "custom-dlq-stream", config.DLQStreamName)
}
