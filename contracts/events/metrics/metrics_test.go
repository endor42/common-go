package metrics

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

func TestNewEventMetrics(t *testing.T) {
	// Create custom registry to avoid conflicts
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	assert.NotNil(t, metrics)
	assert.NotNil(t, metrics.DispatchedTotal)
	assert.NotNil(t, metrics.DispatchFailedTotal)
	assert.NotNil(t, metrics.DispatchDurationSeconds)
	assert.NotNil(t, metrics.ReceivedTotal)
	assert.NotNil(t, metrics.ProcessedTotal)
	assert.NotNil(t, metrics.FailedTotal)
	assert.NotNil(t, metrics.AckFailedTotal)
	assert.NotNil(t, metrics.ProcessingDurationSeconds)
	assert.NotNil(t, metrics.RedisStreamPendingMessages)
	assert.NotNil(t, metrics.RedisStreamDLQMessages)
	assert.NotNil(t, metrics.RedisStreamRetryTotal)
	assert.NotNil(t, metrics.RedisStreamDLQMovedTotal)
	assert.NotNil(t, metrics.RedisStreamDroppedTotal)
	assert.NotNil(t, metrics.ListenerWorkersActive)
	assert.NotNil(t, metrics.ListenerQueueDepth)
}

func TestEventMetrics_DispatchedTotal(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Increment counter
	metrics.DispatchedTotal.WithLabelValues("user.created.v1", "redis_stream").Inc()
	metrics.DispatchedTotal.WithLabelValues("user.created.v1", "redis_stream").Inc()
	metrics.DispatchedTotal.WithLabelValues("user.updated.v1", "memory").Inc()

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Find our metric
	var found bool
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_dispatched_total" {
			found = true
			assert.Equal(t, 2, len(mf.GetMetric())) // 2 unique label combinations
		}
	}
	assert.True(t, found, "events_dispatched_total metric not found")
}

func TestEventMetrics_DispatchDurationSeconds(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Observe durations
	metrics.DispatchDurationSeconds.WithLabelValues("user.created.v1", "redis_stream").Observe(0.001)
	metrics.DispatchDurationSeconds.WithLabelValues("user.created.v1", "redis_stream").Observe(0.002)
	metrics.DispatchDurationSeconds.WithLabelValues("user.created.v1", "redis_stream").Observe(0.005)

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Find our metric
	var found bool
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_dispatch_duration_seconds" {
			found = true
			assert.Equal(t, 1, len(mf.GetMetric())) // 1 label combination
			// Histogram should have count=3
			assert.Equal(t, uint64(3), mf.GetMetric()[0].GetHistogram().GetSampleCount())
		}
	}
	assert.True(t, found, "events_dispatch_duration_seconds metric not found")
}

func TestEventMetrics_RedisStreamPendingMessages(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Set gauge values
	metrics.RedisStreamPendingMessages.WithLabelValues("events").Set(10)
	metrics.RedisStreamPendingMessages.WithLabelValues("events").Set(15) // Update

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Find our metric
	var found bool
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_redis_stream_pending_messages" {
			found = true
			assert.Equal(t, 1, len(mf.GetMetric()))
			assert.Equal(t, 15.0, mf.GetMetric()[0].GetGauge().GetValue())
		}
	}
	assert.True(t, found, "events_redis_stream_pending_messages metric not found")
}

func TestEventMetrics_ProcessingDurationSeconds(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Observe processing times
	metrics.ProcessingDurationSeconds.WithLabelValues("user.created.v1", "email_subscriber").Observe(0.050)
	metrics.ProcessingDurationSeconds.WithLabelValues("user.created.v1", "email_subscriber").Observe(0.100)

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Find our metric
	var found bool
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_processing_duration_seconds" {
			found = true
			assert.Equal(t, uint64(2), mf.GetMetric()[0].GetHistogram().GetSampleCount())
		}
	}
	assert.True(t, found, "events_processing_duration_seconds metric not found")
}

func TestDefault(t *testing.T) {
	// Default should be initialized
	defaultMetrics := Default()
	assert.NotNil(t, defaultMetrics)
	assert.NotNil(t, defaultMetrics.DispatchedTotal)
}

func TestSetDefault(t *testing.T) {
	// Save original default
	originalDefault := Default()

	// Create custom metrics
	registry := prometheus.NewRegistry()
	customMetrics := NewEventMetricsWithRegistry(registry)

	// Set as default
	SetDefault(customMetrics)

	// Verify it's set
	assert.Equal(t, customMetrics, Default())

	// Reset to original default for other tests
	SetDefault(originalDefault)
}

func TestMetricLabels(t *testing.T) {
	registry := prometheus.NewRegistry()
	metrics := NewEventMetricsWithRegistry(registry)

	// Test different label combinations
	metrics.DispatchedTotal.WithLabelValues("user.created.v1", "redis_stream").Inc()
	metrics.DispatchedTotal.WithLabelValues("user.created.v1", "memory").Inc()
	metrics.DispatchedTotal.WithLabelValues("user.updated.v1", "redis_stream").Inc()

	// Collect metrics
	metricFamilies, err := registry.Gather()
	assert.NoError(t, err)

	// Should have 3 different label combinations
	for _, mf := range metricFamilies {
		if mf.GetName() == "events_dispatched_total" {
			assert.Equal(t, 3, len(mf.GetMetric()))
		}
	}
}
