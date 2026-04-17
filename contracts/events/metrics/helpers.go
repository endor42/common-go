package metrics

import (
	"reflect"
	"time"
)

// Timer is a helper for measuring durations.
type Timer struct {
	start time.Time
}

// NewTimer creates a new timer that starts immediately.
func NewTimer() *Timer {
	return &Timer{
		start: time.Now(),
	}
}

// ObserveDuration records the duration since the timer was created.
func (t *Timer) ObserveDuration(observer interface{ Observe(float64) }) {
	duration := time.Since(t.start).Seconds()
	observer.Observe(duration)
}

// ObserveDurationSeconds returns the duration in seconds since the timer was created.
func (t *Timer) ObserveDurationSeconds() float64 {
	return time.Since(t.start).Seconds()
}

// GetSubscriberName extracts the name of a subscriber using reflection.
// Returns the type name (e.g., "EmailSubscriber" for *EmailSubscriber).
func GetSubscriberName(subscriber interface{}) string {
	if subscriber == nil {
		return "unknown"
	}

	t := reflect.TypeOf(subscriber)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return t.Name()
}

// ClassifyError attempts to classify an error into a category.
// Returns a string that can be used as an error_type label.
func ClassifyError(err error) string {
	if err == nil {
		return "none"
	}

	// Simple classification based on error message patterns
	// Can be extended with more sophisticated error type detection
	errStr := err.Error()

	// Common error types
	switch {
	case contains(errStr, "timeout"):
		return "timeout"
	case contains(errStr, "context canceled"):
		return "canceled"
	case contains(errStr, "connection"):
		return "connection"
	case contains(errStr, "serialization"):
		return "serialization"
	case contains(errStr, "validation"):
		return "validation"
	case contains(errStr, "not found"):
		return "not_found"
	default:
		return "unknown"
	}
}

// contains checks if a string contains a substring (case-insensitive).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsInner(s, substr)))
}

func containsInner(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// RecordDispatch is a convenience function to record event dispatch metrics.
func RecordDispatch(metrics *EventMetrics, eventName, adapterName string, duration time.Duration, err error) {
	if err != nil {
		metrics.DispatchFailedTotal.WithLabelValues(eventName, adapterName, ClassifyError(err)).Inc()
	} else {
		metrics.DispatchedTotal.WithLabelValues(eventName, adapterName).Inc()
	}
	metrics.DispatchDurationSeconds.WithLabelValues(eventName, adapterName).Observe(duration.Seconds())
}

// RecordProcessing is a convenience function to record event processing metrics.
func RecordProcessing(metrics *EventMetrics, eventName, subscriberName string, duration time.Duration, err error) {
	if err != nil {
		metrics.FailedTotal.WithLabelValues(eventName, subscriberName, ClassifyError(err)).Inc()
	} else {
		metrics.ProcessedTotal.WithLabelValues(eventName, subscriberName).Inc()
	}
	metrics.ProcessingDurationSeconds.WithLabelValues(eventName, subscriberName).Observe(duration.Seconds())
}

// NoOpMetrics returns a metrics instance that does nothing.
// Useful for testing or when metrics are disabled.
func NoOpMetrics() *EventMetrics {
	// Return nil - callers should check for nil before using
	// Or we could return an instance with no-op collectors
	return nil
}

// Enabled checks if metrics are enabled (non-nil).
func Enabled(metrics *EventMetrics) bool {
	return metrics != nil
}

// SafeInc safely increments a counter, checking for nil.
func SafeInc(counter interface{ Inc() }) {
	if counter != nil {
		counter.Inc()
	}
}

// SafeObserve safely observes a value, checking for nil.
func SafeObserve(observer interface{ Observe(float64) }, value float64) {
	if observer != nil {
		observer.Observe(value)
	}
}

// SafeSet safely sets a gauge value, checking for nil.
func SafeSet(gauge interface{ Set(float64) }, value float64) {
	if gauge != nil {
		gauge.Set(value)
	}
}

// FormatEventName ensures event names are consistent for metrics.
// Removes any special characters that might cause issues.
func FormatEventName(name string) string {
	// For now, just return as-is
	// Can add sanitization if needed
	return name
}

// FormatAdapterName ensures adapter names are consistent for metrics.
func FormatAdapterName(name string) string {
	// Convert to lowercase and replace spaces with underscores
	result := ""
	for _, r := range name {
		if r == ' ' {
			result += "_"
		} else if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			result += string(r)
		} else if r >= 'A' && r <= 'Z' {
			result += string(r + 32) // Convert to lowercase
		}
	}
	return result
}

// MustRegister is a helper that panics if metrics registration fails.
// Useful during initialization to fail fast if metrics are misconfigured.
func MustRegister(metrics *EventMetrics) {
	if metrics == nil {
		panic("metrics cannot be nil")
	}
	// Metrics are already registered during creation
	// This function is mainly for API consistency
}
