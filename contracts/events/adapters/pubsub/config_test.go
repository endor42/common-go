package pubsub

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPubSubConfig_Validate_Required(t *testing.T) {
	tests := []struct {
		name      string
		config    PubSubConfig
		wantError bool
		errorMsg  string
	}{
		{
			name: "missing project ID",
			config: PubSubConfig{
				TopicID:        "events",
				SubscriptionID: "events-sub",
			},
			wantError: true,
			errorMsg:  "ProjectID is required",
		},
		{
			name: "missing topic ID",
			config: PubSubConfig{
				ProjectID:      "my-project",
				SubscriptionID: "events-sub",
			},
			wantError: true,
			errorMsg:  "TopicID is required",
		},
		{
			name: "missing subscription ID",
			config: PubSubConfig{
				ProjectID: "my-project",
				TopicID:   "events",
			},
			wantError: true,
			errorMsg:  "SubscriptionID is required",
		},
		{
			name: "all required fields present",
			config: PubSubConfig{
				ProjectID:      "my-project",
				TopicID:        "events",
				SubscriptionID: "events-sub",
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

func TestPubSubConfig_Validate_Defaults(t *testing.T) {
	config := PubSubConfig{
		ProjectID:      "my-project",
		TopicID:        "events",
		SubscriptionID: "events-sub",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Check defaults
	assert.Equal(t, 1000, config.MaxOutstandingMessages)
	assert.Equal(t, 1e9, float64(config.MaxOutstandingBytes))
	assert.Equal(t, 10, config.NumGoroutines)
	assert.Equal(t, 10*time.Second, config.AckDeadline)
	assert.Equal(t, 60*time.Minute, config.MaxExtension)
	assert.Equal(t, 5, config.MaxDeliveryAttempts)
	assert.False(t, config.EnableOrdering)
}

func TestPubSubConfig_Validate_CustomValues(t *testing.T) {
	config := PubSubConfig{
		ProjectID:              "my-project",
		TopicID:                "custom-events",
		SubscriptionID:         "custom-sub",
		MaxOutstandingMessages: 500,
		MaxOutstandingBytes:    5e8, // 500MB
		NumGoroutines:          20,
		AckDeadline:            30 * time.Second,
		MaxExtension:           120 * time.Minute,
		EnableOrdering:         true,
		OrderingKey:            "user_id",
		DeadLetterTopicID:      "custom-dlq",
		MaxDeliveryAttempts:    3,
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Custom values should be preserved
	assert.Equal(t, 500, config.MaxOutstandingMessages)
	assert.Equal(t, 5e8, float64(config.MaxOutstandingBytes))
	assert.Equal(t, 20, config.NumGoroutines)
	assert.Equal(t, 30*time.Second, config.AckDeadline)
	assert.Equal(t, 120*time.Minute, config.MaxExtension)
	assert.True(t, config.EnableOrdering)
	assert.Equal(t, "user_id", config.OrderingKey)
	assert.Equal(t, "custom-dlq", config.DeadLetterTopicID)
	assert.Equal(t, 3, config.MaxDeliveryAttempts)
}

func TestDefaultPubSubConfig(t *testing.T) {
	config := DefaultPubSubConfig("my-project", "events", "events-sub")

	assert.Equal(t, "my-project", config.ProjectID)
	assert.Equal(t, "events", config.TopicID)
	assert.Equal(t, "events-sub", config.SubscriptionID)
	assert.Equal(t, 1000, config.MaxOutstandingMessages)
	assert.Equal(t, 1e9, float64(config.MaxOutstandingBytes))
	assert.Equal(t, 10, config.NumGoroutines)
	assert.Equal(t, 10*time.Second, config.AckDeadline)
	assert.Equal(t, 60*time.Minute, config.MaxExtension)
	assert.False(t, config.EnableOrdering)
	assert.Equal(t, 5, config.MaxDeliveryAttempts)

	// Should be valid without calling Validate()
	err := config.Validate()
	assert.NoError(t, err)
}

func TestPubSubConfig_OrderingEnabled(t *testing.T) {
	config := PubSubConfig{
		ProjectID:      "my-project",
		TopicID:        "events",
		SubscriptionID: "events-sub",
		EnableOrdering: true,
		OrderingKey:    "user_id",
	}

	err := config.Validate()
	assert.NoError(t, err)

	assert.True(t, config.EnableOrdering)
	assert.Equal(t, "user_id", config.OrderingKey)
}

func TestPubSubConfig_DeadLetterTopic(t *testing.T) {
	config := PubSubConfig{
		ProjectID:         "my-project",
		TopicID:           "events",
		SubscriptionID:    "events-sub",
		DeadLetterTopicID: "events-dlq",
	}

	err := config.Validate()
	assert.NoError(t, err)

	assert.Equal(t, "events-dlq", config.DeadLetterTopicID)
}
