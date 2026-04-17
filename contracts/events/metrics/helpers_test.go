package metrics

import (
	"errors"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

type TestSubscriber struct{}

func TestNewTimer(t *testing.T) {
	timer := NewTimer()
	assert.NotNil(t, timer)
	assert.False(t, timer.start.IsZero())
}

func TestTimer_ObserveDurationSeconds(t *testing.T) {
	timer := NewTimer()
	time.Sleep(10 * time.Millisecond)

	duration := timer.ObserveDurationSeconds()
	assert.GreaterOrEqual(t, duration, 0.01) // At least 10ms
}

func TestTimer_ObserveDuration(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	timer := NewTimer()
	time.Sleep(10 * time.Millisecond)

	histogram := metrics.DispatchDurationSeconds.WithLabelValues("test.v1", "memory")
	timer.ObserveDuration(histogram)

	// Verify it was recorded
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	found := false
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_dispatch_duration_seconds" {
			found = true
			assert.Equal(t, uint64(1), mf.GetMetric()[0].GetHistogram().GetSampleCount())
		}
	}
	assert.True(t, found)
}

func TestGetSubscriberName(t *testing.T) {
	tests := []struct {
		name       string
		subscriber interface{}
		want       string
	}{
		{
			name:       "struct pointer",
			subscriber: &TestSubscriber{},
			want:       "TestSubscriber",
		},
		{
			name:       "nil subscriber",
			subscriber: nil,
			want:       "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetSubscriberName(tt.subscriber)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil error",
			err:  nil,
			want: "none",
		},
		{
			name: "timeout error",
			err:  errors.New("connection timeout"),
			want: "timeout",
		},
		{
			name: "context canceled",
			err:  errors.New("context canceled"),
			want: "canceled",
		},
		{
			name: "connection error",
			err:  errors.New("connection refused"),
			want: "connection",
		},
		{
			name: "serialization error",
			err:  errors.New("serialization failed"),
			want: "serialization",
		},
		{
			name: "validation error",
			err:  errors.New("validation error: invalid field"),
			want: "validation",
		},
		{
			name: "not found error",
			err:  errors.New("user not found"),
			want: "not_found",
		},
		{
			name: "unknown error",
			err:  errors.New("something went wrong"),
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyError(tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRecordDispatch(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Record successful dispatch
	RecordDispatch(metrics, "user.created.v1", "redis_stream", 5*time.Millisecond, nil)

	// Record failed dispatch
	RecordDispatch(metrics, "user.created.v1", "redis_stream", 10*time.Millisecond, errors.New("connection timeout"))

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Verify dispatched total
	foundDispatched := false
	foundFailed := false
	foundDuration := false

	for _, mf := range metricFamilies {
		switch mf.GetName() {
		case "events_dispatched_total":
			foundDispatched = true
			assert.Equal(t, 1.0, mf.GetMetric()[0].GetCounter().GetValue())
		case "events_dispatch_failed_total":
			foundFailed = true
			assert.Equal(t, 1.0, mf.GetMetric()[0].GetCounter().GetValue())
		case "events_dispatch_duration_seconds":
			foundDuration = true
			assert.Equal(t, uint64(2), mf.GetMetric()[0].GetHistogram().GetSampleCount())
		}
	}

	assert.True(t, foundDispatched)
	assert.True(t, foundFailed)
	assert.True(t, foundDuration)
}

func TestRecordProcessing(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Record successful processing
	RecordProcessing(metrics, "user.created.v1", "email_subscriber", 50*time.Millisecond, nil)

	// Record failed processing
	RecordProcessing(metrics, "user.created.v1", "email_subscriber", 100*time.Millisecond, errors.New("SMTP error"))

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	foundProcessed := false
	foundFailed := false

	for _, mf := range metricFamilies {
		switch mf.GetName() {
		case "events_processed_total":
			foundProcessed = true
		case "events_failed_total":
			foundFailed = true
		}
	}

	assert.True(t, foundProcessed)
	assert.True(t, foundFailed)
}

func TestEnabled(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	assert.True(t, Enabled(metrics))
	assert.False(t, Enabled(nil))
}

func TestFormatAdapterName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "lowercase",
			input: "redis_stream",
			want:  "redis_stream",
		},
		{
			name:  "uppercase",
			input: "REDIS_STREAM",
			want:  "redis_stream",
		},
		{
			name:  "mixed case",
			input: "RedisStream",
			want:  "redisstream",
		},
		{
			name:  "with spaces",
			input: "Redis Stream",
			want:  "redis_stream",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatAdapterName(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFormatEventName(t *testing.T) {
	name := "user.created.v1"
	assert.Equal(t, "user.created.v1", FormatEventName(name))
}
