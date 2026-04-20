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
				DefaultTopic:   "events",
				SubscriptionID: "events-sub",
			},
			wantError: true,
			errorMsg:  "ProjectID is required",
		},
		{
			name: "missing subscription ID",
			config: PubSubConfig{
				ProjectID:    "my-project",
				DefaultTopic: "events",
			},
			wantError: true,
			errorMsg:  "SubscriptionID is required",
		},
		{
			name: "missing default topic (single strategy)",
			config: PubSubConfig{
				ProjectID:      "my-project",
				SubscriptionID: "events-sub",
				TopicStrategy:  TopicStrategySingle,
			},
			wantError: true,
			errorMsg:  "DefaultTopic is required",
		},
		{
			name: "all required fields present",
			config: PubSubConfig{
				ProjectID:      "my-project",
				DefaultTopic:   "events",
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
		DefaultTopic:   "events",
		SubscriptionID: "events-sub",
	}

	err := config.Validate()
	assert.NoError(t, err)

	// Check defaults
	assert.Equal(t, TopicStrategySingle, config.TopicStrategy)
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
		DefaultTopic:           "custom-events",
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
	assert.Equal(t, TopicStrategySingle, config.TopicStrategy)
	assert.Equal(t, "events", config.DefaultTopic)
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

func TestDomainPubSubConfig(t *testing.T) {
	config := DomainPubSubConfig("my-project", "events-", "events-sub")

	assert.Equal(t, "my-project", config.ProjectID)
	assert.Equal(t, TopicStrategyDomain, config.TopicStrategy)
	assert.Equal(t, "events-", config.TopicPrefix)
	assert.Equal(t, "events-default", config.DefaultTopic)
	assert.Equal(t, "events-sub", config.SubscriptionID)

	err := config.Validate()
	assert.NoError(t, err)
}

func TestPubSubConfig_OrderingEnabled(t *testing.T) {
	config := PubSubConfig{
		ProjectID:      "my-project",
		DefaultTopic:   "events",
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
		DefaultTopic:      "events",
		SubscriptionID:    "events-sub",
		DeadLetterTopicID: "events-dlq",
	}

	err := config.Validate()
	assert.NoError(t, err)

	assert.Equal(t, "events-dlq", config.DeadLetterTopicID)
}

func TestPubSubConfig_GetTopicForEvent_Single(t *testing.T) {
	config := DefaultPubSubConfig("my-project", "events", "events-sub")

	assert.Equal(t, "events", config.GetTopicForEvent("user.created.v1"))
	assert.Equal(t, "events", config.GetTopicForEvent("order.created.v1"))
	assert.Equal(t, "events", config.GetTopicForEvent("payment.processed.v2"))
}

func TestPubSubConfig_GetTopicForEvent_Domain(t *testing.T) {
	config := DomainPubSubConfig("my-project", "events-", "events-sub")

	assert.Equal(t, "events-user", config.GetTopicForEvent("user.created.v1"))
	assert.Equal(t, "events-user", config.GetTopicForEvent("user.updated.v1"))
	assert.Equal(t, "events-order", config.GetTopicForEvent("order.created.v1"))
	assert.Equal(t, "events-payment", config.GetTopicForEvent("payment.processed.v2"))
	assert.Equal(t, "events-invalid", config.GetTopicForEvent("invalid")) // Extracts "invalid" as domain
}

func TestPubSubConfig_GetTopicForEvent_WithOverrides(t *testing.T) {
	config := DomainPubSubConfig("my-project", "events-", "events-sub")
	config.TopicOverrides = map[string]string{
		"audit.*.*":    "events-audit",
		"*.critical.*": "events-critical",
	}

	// Overrides take precedence
	assert.Equal(t, "events-audit", config.GetTopicForEvent("audit.login.v1"))
	assert.Equal(t, "events-audit", config.GetTopicForEvent("audit.logout.v1"))
	assert.Equal(t, "events-critical", config.GetTopicForEvent("user.critical.v1"))
	assert.Equal(t, "events-critical", config.GetTopicForEvent("order.critical.v2"))

	// Domain strategy for non-matching
	assert.Equal(t, "events-user", config.GetTopicForEvent("user.created.v1"))
	assert.Equal(t, "events-order", config.GetTopicForEvent("order.created.v1"))
}

func TestPubSubConfig_GetTopicForEvent_Custom(t *testing.T) {
	config := PubSubConfig{
		ProjectID:      "my-project",
		SubscriptionID: "events-sub",
		TopicStrategy:  TopicStrategyCustom,
		DefaultTopic:   "events-default",
		TopicRouter: func(eventName string) string {
			if eventName == "special.event.v1" {
				return "special-topic"
			}
			return ""
		},
	}

	err := config.Validate()
	assert.NoError(t, err)

	assert.Equal(t, "special-topic", config.GetTopicForEvent("special.event.v1"))
	assert.Equal(t, "events-default", config.GetTopicForEvent("other.event.v1")) // Falls back
}

func TestExtractDomain(t *testing.T) {
	tests := []struct {
		eventName string
		want      string
	}{
		{"user.created.v1", "user"},
		{"order.processed.v2", "order"},
		{"payment.completed.v1", "payment"},
		{"singlename", "singlename"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.eventName, func(t *testing.T) {
			got := extractDomain(tt.eventName)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern   string
		eventName string
		want      bool
	}{
		{"*", "anything", true},
		{"user.*", "user.created", true},      // Match - 2 parts
		{"user.*.*", "user.created.v1", true}, // Match - 3 parts
		{"*.created.*", "user.created.v1", true},
		{"*.created.*", "order.created.v2", true},
		{"audit.*.*", "audit.login.v1", true},
		{"audit.*.*", "user.login.v1", false},
		{"exact.match", "exact.match", true},
		{"exact.match", "different", false},
		{"user.*", "user.created.v1", false}, // Different length (2 vs 3)
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.eventName, func(t *testing.T) {
			got := matchPattern(tt.pattern, tt.eventName)
			assert.Equal(t, tt.want, got, "pattern=%s eventName=%s", tt.pattern, tt.eventName)
		})
	}
}
