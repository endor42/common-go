package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Namespace for all event dispatcher metrics.
const (
	namespace = "events"
)

// EventMetrics holds all Prometheus metrics for the event dispatcher system.
type EventMetrics struct {
	// Dispatcher metrics
	DispatchedTotal         *prometheus.CounterVec
	DispatchFailedTotal     *prometheus.CounterVec
	DispatchDurationSeconds *prometheus.HistogramVec

	// Listener metrics
	ReceivedTotal             *prometheus.CounterVec
	ProcessedTotal            *prometheus.CounterVec
	FailedTotal               *prometheus.CounterVec
	AckFailedTotal            *prometheus.CounterVec
	ProcessingDurationSeconds *prometheus.HistogramVec

	// Redis adapter metrics
	RedisStreamPendingMessages *prometheus.GaugeVec
	RedisStreamDLQMessages     *prometheus.GaugeVec
	RedisStreamRetryTotal      *prometheus.CounterVec
	RedisStreamDLQMovedTotal   *prometheus.CounterVec
	RedisStreamDroppedTotal    *prometheus.CounterVec

	// Worker pool metrics
	ListenerWorkersActive *prometheus.GaugeVec
	ListenerQueueDepth    *prometheus.GaugeVec
}

// NewEventMetrics creates and registers all event dispatcher metrics.
//
// These metrics are automatically registered with the default Prometheus registry.
// If you need to use a custom registry, use NewEventMetricsWithRegistry instead.
func NewEventMetrics() *EventMetrics {
	return NewEventMetricsWithRegistry(prometheus.DefaultRegisterer)
}

// NewEventMetricsWithRegistry creates and registers metrics with a custom registry.
func NewEventMetricsWithRegistry(registerer prometheus.Registerer) *EventMetrics {
	factory := promauto.With(registerer)

	return &EventMetrics{
		// Dispatcher metrics
		DispatchedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "dispatched_total",
				Help:      "Total number of events dispatched",
			},
			[]string{"event_name", "adapter"},
		),

		DispatchFailedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "dispatch_failed_total",
				Help:      "Total number of failed event dispatches",
			},
			[]string{"event_name", "adapter", "error_type"},
		),

		DispatchDurationSeconds: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "dispatch_duration_seconds",
				Help:      "Event dispatch duration in seconds",
				Buckets:   prometheus.DefBuckets, // Default: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
			},
			[]string{"event_name", "adapter"},
		),

		// Listener metrics
		ReceivedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "received_total",
				Help:      "Total number of events received by listeners",
			},
			[]string{"event_name"},
		),

		ProcessedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "processed_total",
				Help:      "Total number of events successfully processed",
			},
			[]string{"event_name", "subscriber"},
		),

		FailedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "failed_total",
				Help:      "Total number of events that failed processing",
			},
			[]string{"event_name", "subscriber", "error_type"},
		),

		AckFailedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "ack_failed_total",
				Help:      "Total number of failed event acknowledgments (ack or nack)",
			},
			[]string{"event_name", "action"},
		),

		ProcessingDurationSeconds: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "processing_duration_seconds",
				Help:      "Event processing duration in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"event_name", "subscriber"},
		),

		// Redis adapter metrics
		RedisStreamPendingMessages: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "redis",
				Name:      "stream_pending_messages",
				Help:      "Number of pending messages in Redis Stream",
			},
			[]string{"stream_name"},
		),

		RedisStreamDLQMessages: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "redis",
				Name:      "stream_dlq_messages",
				Help:      "Number of messages in Dead Letter Queue",
			},
			[]string{"stream_name"},
		),

		RedisStreamRetryTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "redis",
				Name:      "stream_retry_total",
				Help:      "Total number of message retries",
			},
			[]string{"stream_name"},
		),

		RedisStreamDLQMovedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "redis",
				Name:      "stream_dlq_moved_total",
				Help:      "Total number of messages moved to DLQ",
			},
			[]string{"stream_name"},
		),

		RedisStreamDroppedTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "redis",
				Name:      "stream_dropped_total",
				Help:      "Total number of messages dropped after exhausting retries with the DLQ disabled",
			},
			[]string{"stream_name"},
		),

		// Worker pool metrics
		ListenerWorkersActive: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "listener_workers_active",
				Help:      "Number of active worker goroutines",
			},
			[]string{"listener_id"},
		),

		ListenerQueueDepth: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "listener_queue_depth",
				Help:      "Number of events queued for processing",
			},
			[]string{"listener_id"},
		),
	}
}

// defaultMetrics is the global default metrics instance.
var defaultMetrics *EventMetrics

// init initializes the default metrics.
func init() {
	defaultMetrics = NewEventMetrics()
}

// Default returns the global default metrics instance.
func Default() *EventMetrics {
	return defaultMetrics
}

// SetDefault sets the global default metrics instance.
// This is useful for testing or using a custom registry.
func SetDefault(metrics *EventMetrics) {
	defaultMetrics = metrics
}
